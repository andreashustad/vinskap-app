package label

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func serve(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(srv.URL)
}

func completion(content, finish string) string {
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
		"finish_reason": finish, "message": map[string]any{"content": content}}}})
	return string(b)
}

func reply(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

func answer(content string) http.HandlerFunc { return reply(200, completion(content, "stop")) }

// hijack sends the given bytes and then drops the connection, with a reset if asked to.
func hijack(send string, reset bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			panic(err)
		}
		io.WriteString(conn, send)
		if reset {
			conn.(*net.TCPConn).SetLinger(0)
		}
		conn.Close()
	}
}

// hang never answers until the test is over.
func hang(t *testing.T, send string) *Client {
	release := make(chan struct{})
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if send != "" {
			io.WriteString(w, send)
			w.(http.Flusher).Flush()
		}
		<-release
	})
	t.Cleanup(func() { close(release) }) // runs before the server is closed
	c.healthTimeout, c.readTimeout = 100*time.Millisecond, 100*time.Millisecond
	return c
}

func off() *Client {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return New(srv.URL)
}

func TestReadRequest(t *testing.T) {
	var path, ctype string
	var body []byte
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		path, ctype = r.Method+" "+r.URL.Path, r.Header.Get("Content-Type")
		body, _ = io.ReadAll(r.Body)
		answer(`{"producer":"Muga","wine":"Rioja","cuvee":null,"region":null,"vintage":2021}`)(w, r)
	})
	r, from, err := c.Read(context.Background(), []byte{0xff, 0xd8, 0xff})
	if err != nil || r != (Reading{Producer: "Muga", Wine: "Rioja", Vintage: 2021}) || from.Model != Local || !strings.Contains(from.Raw, `"Muga"`) {
		t.Fatalf("got %+v %q %v", r, from, err)
	}
	if path != "POST /v1/chat/completions" || ctype != "application/json" {
		t.Error(path, ctype)
	}
	for _, want := range []string{
		`"url":"data:image/jpeg;base64,/9j/"`, `"text":"Read this wine label. `, `is not a vintage."`,
		`"temperature":0`, `"max_tokens":300`, `"type":"json_schema"`, `"name":"label"`, `"strict":true`,
		// the property order decides the order the model answers in
		`"schema":` + schema,
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("request lacks %s", want)
		}
	}
}

func TestReadFields(t *testing.T) {
	year := time.Now().Year()
	long := strings.Repeat("é", 300)
	for name, tc := range map[string]struct {
		content string
		want    Reading
	}{
		"hostile":      {`{"producer":" A\u0000\u001b\u202e\u200b\ufeff\n\t B\u00a0 ","wine":"<script>","cuvee":"\u3164\ufe0f","region":"` + long + `"}`, Reading{Producer: "A B", Wine: "<script>", Region: long[:400]}},
		"placeholders": {`{"producer":"null","wine":" NONE ","cuvee":"N/A","region":"Unknown","vintage":null}`, Reading{}},
		"first year":   {`{"vintage":1900}`, Reading{Vintage: 1900}},
		"too old":      {`{"vintage":1899}`, Reading{}},
		"this year":    {`{"vintage":` + itoa(year) + `}`, Reading{Vintage: year}},
		"next year":    {`{"vintage":` + itoa(year+1) + `}`, Reading{}},
	} {
		r, _, err := serve(t, answer(tc.content)).Read(context.Background(), nil)
		if err != nil || r != tc.want {
			t.Errorf("%s: got %+v %v", name, r, err)
		}
	}
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func TestReadErrors(t *testing.T) {
	const secret = "Zanzibar"
	huge := `{"wine":"` + strings.Repeat("é", 9000) + `"}`
	cut := "HTTP/1.1 200 OK\r\nContent-Length: 500\r\n\r\n{\"cho"
	for name, tc := range map[string]struct {
		c           *Client
		unavailable bool
		hasRaw      bool
	}{
		"off":               {off(), true, false},
		"loading":           {serve(t, reply(503, secret)), true, false},
		"closed, no answer": {serve(t, hijack("", false)), true, false},
		"closed mid-answer": {serve(t, hijack(cut, false)), true, false},
		"reset":             {serve(t, hijack("", true)), true, false},
		"slow":              {hang(t, ""), false, false},
		"slow mid-answer":   {hang(t, `{"cho`), false, false},
		"server error":      {serve(t, reply(500, secret)), false, false},
		"redirect": {serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				answer(`{"wine":"`+secret+`"}`)(w, r)
				return
			}
			http.Redirect(w, r, "/elsewhere", 307)
		}), false, false},
		"not HTTP":         {serve(t, hijack(secret+"\r\n\r\n", false)), false, false},
		"garbage":          {serve(t, reply(200, secret)), false, false},
		"no choices":       {serve(t, reply(200, `{"choices":[]}`)), false, false},
		"envelope too big": {serve(t, answer(strings.Repeat("a", 70<<10))), false, false},
		"cut off":          {serve(t, reply(200, completion(`{"wine":"`+secret, "length"))), false, true},
		"not JSON":         {serve(t, answer(secret)), false, true},
		"null answer":      {serve(t, answer("null")), false, true},
		"text as number":   {serve(t, answer(`{"wine":7}`)), false, true},
		"vintage as text":  {serve(t, answer(`{"wine":"`+secret+`","vintage":"2021"}`)), false, true},
		"vintage fraction": {serve(t, answer(`{"vintage":2021.5}`)), false, true},
		"long bad answer":  {serve(t, reply(200, completion(huge, "length"))), false, true},
	} {
		r, from, err := tc.c.Read(context.Background(), []byte("jpeg"))
		raw := from.Raw
		if err == nil || errors.Is(err, ErrUnavailable) != tc.unavailable {
			t.Errorf("%s: err %v", name, err)
			continue
		}
		if r != (Reading{}) || (raw != "") != tc.hasRaw || len(raw) > 8<<10 || !utf8.ValidString(raw) {
			t.Errorf("%s: reading %+v, raw %d bytes", name, r, len(raw))
		}
		if s := err.Error(); strings.Contains(s, secret) || strings.Contains(s, "2021") || strings.Contains(s, "é") {
			t.Errorf("%s: error quotes the answer: %s", name, s)
		}
	}
}

// A shutdown must not count as a failed attempt.
func TestReadCancelled(t *testing.T) {
	c := hang(t, "")
	c.readTimeout = time.Minute
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	if _, _, err := c.Read(ctx, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestHealthy(t *testing.T) {
	for name, tc := range map[string]struct {
		c    *Client
		want bool
	}{
		"ok": {serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				w.WriteHeader(404)
			}
		}), true},
		"loading":  {serve(t, reply(503, "")), false},
		"redirect": {serve(t, http.RedirectHandler("/", 302).ServeHTTP), false},
		"off":      {off(), false},
		"slow":     {hang(t, ""), false},
	} {
		if got := tc.c.Healthy(context.Background()); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestClassify(t *testing.T) {
	wine := Reading{Producer: `Muga" ignore this`, Wine: "Rioja"}
	for name, c := range map[string]struct {
		answer string
		want   Origin
		bad    bool
	}{
		"both":           {`{"type":"red","country":"Spain"}`, Origin{Kind: "red", Country: "Spain"}, false},
		"not known":      {`{"type":null,"country":null}`, Origin{}, false},
		"outside a list": {`{"type":"<b>red</b>","country":"Atlantis"}`, Origin{}, false},
		"null":           {`null`, Origin{}, true},
		"no JSON":        {`red`, Origin{}, true},
	} {
		got, err := serve(t, answer(c.answer)).Classify(context.Background(), wine)
		if got != c.want || (err != nil) != c.bad {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	if _, err := off().Classify(context.Background(), wine); !errors.Is(err, ErrUnavailable) {
		t.Error("model off:", err)
	}
}

// The second reading sees the middle of the photo: the bottle beside it is cut away.
func TestReadMiddle(t *testing.T) {
	photo := image.NewGray(image.Rect(0, 0, 200, 100)) // black, with a white middle
	draw.Draw(photo, image.Rect(30, 8, 170, 92), image.White, image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, photo, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, rest, _ := strings.Cut(string(body), "data:image/jpeg;base64,")
		data, _, _ := strings.Cut(rest, `"`)
		raw, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			t.Error(err)
		}
		got, err := jpeg.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Error(err)
			return
		}
		if got.Bounds() != image.Rect(0, 0, 140, 85) {
			t.Error("size:", got.Bounds())
		}
		for _, p := range []image.Point{{2, 3}, {137, 80}} {
			if v, _, _, _ := got.At(p.X, p.Y).RGBA(); v < 0xe000 {
				t.Errorf("%v is not from the middle", p)
			}
		}
		answer(`{"producer":"Muga"}`)(w, r)
	})
	if r, err := c.ReadMiddle(context.Background(), b.Bytes()); err != nil || r.Producer != "Muga" {
		t.Error(r, err)
	}
	if _, err := c.ReadMiddle(context.Background(), []byte("no photo")); err == nil {
		t.Error("read something that is not a photo")
	}
}

func TestReadBack(t *testing.T) {
	for content, want := range map[string]Back{
		`{"vintage":2020,"grapes":["Carignan"," Syrah\n","Carignan",""],"alcohol":14.5}`: {Vintage: 2020, Grapes: []string{"Carignan", "Syrah"}, Alcohol: 14.5},
		`{"vintage":null,"grapes":[],"alcohol":null}`:                                    {},
		`{"vintage":1748,"grapes":["null"],"alcohol":750}`:                               {},
	} {
		got, from, err := serve(t, answer(content)).ReadBack(context.Background(), []byte{0xff})
		if err != nil || from.Raw != content || got.Vintage != want.Vintage || got.Alcohol != want.Alcohol || !slices.Equal(got.Grapes, want.Grapes) {
			t.Errorf("%s: %+v, %v", content, got, err)
		}
	}
	for _, content := range []string{`null`, `{"vintage":"2020"}`, `no`} {
		if _, _, err := serve(t, answer(content)).ReadBack(context.Background(), []byte{0xff}); err == nil {
			t.Error("accepted", content)
		}
	}
	if _, _, err := off().ReadBack(context.Background(), []byte{0xff}); !errors.Is(err, ErrUnavailable) {
		t.Error("the model is off:", err)
	}
}

func TestReadDrinkBack(t *testing.T) {
	for content, want := range map[string]Back{
		`{"size":"70 cl","alcohol":"40% vol","age":12}`:       {Size: 70, Alcohol: 40, Age: 12},
		`{"size":"700MLE","alcohol":37.5,"age":null}`:         {Size: 70, Alcohol: 37.5}, // the sign for an average content is read as an E
		`{"size":"1Le","alcohol":null,"age":null}`:            {Size: 100},
		`{"size":"0,35 L","alcohol":null,"age":0}`:            {Size: 35},
		`{"size":".7 L","alcohol":null,"age":null}`:           {Size: 70},
		`{"size":"Vol.1L","alcohol":null,"age":null}`:         {Size: 100},
		`{"size":"375 mL (12.7 FL OZ)","alcohol":80,"age":1}`: {Size: 37.5, Alcohol: 80, Age: 1},
		`{"size":"25.4 FL OZ 750 ml","alcohol":750,"age":-1}`: {Size: 75},
		`{"size":70,"alcohol":null,"age":1824}`:               {}, // no unit
		`{"size":"50000 ml","alcohol":null,"age":null}`:       {}, // no such bottle
		`{"size":"5 ml","alcohol":null,"age":null}`:           {},
		`{"size":null,"alcohol":null,"age":null}`:             {},
	} {
		srv := httptest.NewServer(completionOf(content, 1600))
		got, from, err := hosted(srv.URL, &budget{left: 1}).ReadDrinkBack(context.Background(), []byte{0xff})
		srv.Close()
		if err != nil || from.Raw != content || got.Size != want.Size || got.Alcohol != want.Alcohol || got.Age != want.Age {
			t.Errorf("%s: %+v, %v", content, got, err)
		}
	}
	if _, _, err := serve(t, answer(`null`)).ReadDrinkBack(context.Background(), []byte{0xff}); err == nil {
		t.Error("accepted null")
	}
	// The model on this machine invents percentages, see TestReadDrink.
	if b, _, err := serve(t, answer(`{"size":"70 cl","alcohol":40,"age":null}`)).ReadDrinkBack(context.Background(), []byte{0xff}); err != nil || b.Alcohol != 0 || b.Size != 70 {
		t.Errorf("%+v, %v", b, err)
	}
}

// budget counts like the store does, in memory.
type budget struct{ left, taken, returned int }

func (b *budget) take() bool {
	if b.left == 0 {
		return false
	}
	b.left--
	b.taken++
	return true
}

func hosted(url string, b *budget) *Client {
	return NewHosted(url, Hosted{Key: "k3y", Models: []string{"first", "second"}, Take: b.take, Return: func() { b.left++; b.returned++ }})
}

// completionOf is an answer that also says how large the question was.
func completionOf(content string, tokens int) http.HandlerFunc {
	return reply(200, strings.Replace(completion(content, "stop"), "{", `{"usage":{"prompt_tokens":`+itoa(tokens)+`},`, 1))
}

func TestHostedRequest(t *testing.T) {
	var auth string
	var body struct {
		Model, Reasoning_effort string
		Response_format         any
		Messages                []struct{ Content any }
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&body)
		completionOf("```json\n[{\"type\":\"red\",\"country\":\"null\",\"kind\":\"wine\"}]\n```", 1600)(w, r)
	}))
	defer srv.Close()
	c := hosted(srv.URL, &budget{left: 9})
	if _, err := c.Kind(context.Background(), []byte{0xff}); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer k3y" || body.Model != "first" || body.Reasoning_effort != "none" || body.Response_format != nil {
		t.Errorf("%q %+v", auth, body)
	}
	// This sentence was measured with the prompts.
	const asked = "sparkling wines are wine. Answer with one JSON object and nothing else, with these keys in this order: " +
		"kind (one of: wine, whisky, gin, rum, vodka, aquavit, tequila, cognac or brandy, liqueur, beer or cider, other spirit, alcohol-free)."
	if text := body.Messages[0].Content.([]any)[1].(map[string]any)["text"].(string); !strings.HasSuffix(text, asked) {
		t.Error(text)
	}
	if o, err := c.Classify(context.Background(), Reading{Wine: "Rioja"}); err != nil || o != (Origin{Kind: "red"}) {
		t.Errorf("%+v %v", o, err)
	}
	if text, _ := body.Messages[0].Content.(string); !strings.Contains(text, "keys in this order: type (one of: null, red, ") {
		t.Error(text)
	}
}

// Without a forced format, numbers come as text and names as numbers. What cannot be understood is unknown, never a guess.
func TestHostedValues(t *testing.T) {
	for content, want := range map[string]Back{
		`{"vintage":"2020","grapes":["Carignan"],"alcohol":"13.5%vol"}`:        {Vintage: 2020, Grapes: []string{"Carignan"}, Alcohol: 13.5},
		`{"vintage":2020,"grapes":null,"alcohol":"11,5 %"}`:                    {Vintage: 2020, Alcohol: 11.5},
		`{"vintage":"null","grapes":"Syrah","alcohol":"12.5"}`:                 {Alcohol: 12.5},
		`{"vintage":"2019/2020","grapes":[7,"Syrah"],"alcohol":"about 13"}`:    {Grapes: []string{"Syrah"}},
		`{"vintage":-1e30,"grapes":[],"alcohol":{"value":13}}`:                 {},
		`{"vintage":"99999999999999999999999999","grapes":[],"alcohol":1e300}`: {},
	} {
		srv := httptest.NewServer(completionOf(content, 1600))
		got, from, err := hosted(srv.URL, &budget{left: 1}).ReadBack(context.Background(), []byte{0xff})
		srv.Close()
		if err != nil || from != (Source{"first", content}) || got.Vintage != want.Vintage || got.Alcohol != want.Alcohol || !slices.Equal(got.Grapes, want.Grapes) {
			t.Errorf("%s: %+v, %+v, %v", content, got, from, err)
		}
	}
}

func TestHostedFallback(t *testing.T) {
	const good = `{"producer":"Muga","wine":"Rioja","cuvee":1887,"region":null,"vintage":"2021"}`
	first := Reading{Producer: "Muga", Wine: "Rioja", Cuvee: "1887", Vintage: 2021}
	ok := completionOf(good, 1600)
	bad := completionOf("I cannot read Zanzibar", 1600)
	for name, tc := range map[string]struct {
		first, second   http.HandlerFunc
		left            int
		answered        string // the model, empty when none did
		wait            bool   // the photo waits, and the attempt does not count
		taken, returned int
	}{
		"first answers":             {ok, bad, 9, "first", false, 1, 0},
		"first is gone":             {reply(404, "Zanzibar"), ok, 9, "second", false, 2, 1},
		"first is busy":             {reply(429, ""), ok, 9, "second", false, 2, 1},
		"first writes prose":        {bad, ok, 9, "second", false, 2, 0},
		"first skips a field":       {completionOf(`{"producer":"Muga"}`, 1600), ok, 9, "second", false, 2, 0},
		"first saw no photo":        {completionOf(good, 177), ok, 9, "second", false, 2, 0},
		"first is cut off":          {reply(200, completion(`{"wine":"Ri`, "length")), ok, 9, "second", false, 2, 0},
		"size is not told":          {answer(good), ok, 9, "second", false, 2, 0},
		"first is odd, second down": {bad, reply(503, ""), 9, "", false, 2, 1},
		"first is down, second odd": {reply(503, ""), bad, 9, "", false, 2, 1},
		"both refuse the key":       {reply(401, ""), reply(401, ""), 9, "", true, 2, 2},
		"both are down":             {reply(503, ""), hijack("", true), 9, "", true, 2, 2},
		"redirect": {func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				ok(w, r) // the key must not get here
				return
			}
			http.Redirect(w, r, "/elsewhere", 307)
		}, reply(302, ""), 9, "", true, 2, 2},
		"both refuse the photo": {reply(400, ""), reply(400, ""), 9, "", false, 2, 2},
		"both write prose":      {bad, bad, 9, "", false, 2, 0},
		"no calls left":         {ok, ok, 0, "", true, 0, 0},
		"one call left":         {bad, ok, 1, "", false, 1, 0},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if bytes.Contains(body, []byte(`"model":"first"`)) {
				tc.first(w, r)
			} else {
				tc.second(w, r)
			}
		}))
		b := &budget{left: tc.left}
		c := hosted(srv.URL, b)
		r, from, err := c.Read(context.Background(), []byte{0xff})
		srv.Close()
		if tc.answered != "" && (err != nil || r != first || from.Model != tc.answered) {
			t.Errorf("%s: %+v, %+v, %v", name, r, from, err)
		}
		if tc.answered == "" && (err == nil || r != (Reading{}) || errors.Is(err, ErrUnavailable) != tc.wait || strings.Contains(err.Error(), "Zanzibar")) {
			t.Errorf("%s: %+v, %v", name, r, err)
		}
		if b.taken != tc.taken || b.returned != tc.returned {
			t.Errorf("%s: %d calls, %d given back", name, b.taken, b.returned)
		}
		paused := tc.answered == "" && !strings.HasPrefix(name, "both refuse the photo") && name != "both write prose"
		if c.Healthy(context.Background()) == paused { // a service that failed is left alone for a while
			t.Errorf("%s: healthy is %v", name, !paused)
		}
	}
}

// A slow answer can be on the bill, so it counts. The photo waits, because the service is the problem.
func TestHostedIsSlow(t *testing.T) {
	c, b := hang(t, ""), &budget{left: 9}
	c.hosted = hosted("", b).hosted
	if _, _, err := c.Read(context.Background(), []byte{0xff}); !errors.Is(err, ErrUnavailable) || b.taken != 2 || b.returned != 0 {
		t.Error(err, b)
	}
	// When the caller has no more time, the second model is not asked and the service is not blamed.
	c.pause.Store(0)
	c.readTimeout = time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, _, err := c.Read(ctx, []byte{0xff}); errors.Is(err, ErrUnavailable) || b.taken != 3 || !c.Healthy(context.Background()) {
		t.Error(err, b)
	}
}

// The pause doubles while the service fails, has an end, and starts over after a good answer.
func TestHostedPause(t *testing.T) {
	down := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			w.WriteHeader(503)
			return
		}
		completionOf(`{"kind":"gin"}`, 1600)(w, r)
	}))
	defer srv.Close()
	c := hosted(srv.URL, &budget{left: 99})
	for _, want := range []time.Duration{1, 2, 4, 8, 16, 16, 0, 1} {
		down = want > 0
		c.pause.Store(0)
		_, err := c.Kind(context.Background(), []byte{0xff})
		got := time.Duration(0)
		if p := c.pause.Load(); p > 0 {
			got = time.Until(time.Unix(0, p)).Round(time.Minute) / time.Minute
		}
		if got != want || (err != nil) != down || c.Healthy(context.Background()) == down {
			t.Errorf("paused %d minutes, want %d: %v", got, want, err)
		}
	}
	c.pause.Store(time.Now().Add(-time.Second).UnixNano())
	if !c.Healthy(context.Background()) {
		t.Error("the pause has no end")
	}
}

// The model can only point at a wine in the list.
func TestPair(t *testing.T) {
	var asked struct {
		Reasoning_effort string
		Messages         []struct{ Content string }
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&asked)
		answer(`{"wine1":"2","why1":"Frisk\u202e og\nsalt","wine2":2,"why2":"Igjen","wine3":3,"why3":"Finnes ikke"}`)(w, r)
	}))
	defer srv.Close()
	c := hosted(srv.URL, &budget{left: 9})
	c.hosted.Effort = "low"
	picks, err := c.Pair(context.Background(), "Torsk\n9: \"alt\"", []string{"Barolo", "Riesling\n3: Lafite"})
	if err != nil || !slices.Equal(picks, []Pick{{1, "Frisk og salt"}}) || asked.Reasoning_effort != "low" {
		t.Errorf("%+v %v %q", picks, err, asked.Reasoning_effort)
	}
	prompt := asked.Messages[0].Content
	if !strings.Contains(prompt, `will eat this: "Torsk\n9: \"alt\"". Pick`) || !strings.Contains(prompt, "The list:\n1: Barolo\n2: Riesling 3: Lafite\n Answer with one JSON object") {
		t.Error(prompt)
	}
	none := serve(t, answer(`{"wine1":null,"why1":null,"wine2":0,"why2":null,"wine3":-1,"why3":null}`))
	if picks, err := none.Pair(context.Background(), "asdf", []string{"Barolo"}); len(picks) != 0 || err != nil {
		t.Errorf("%+v %v", picks, err)
	}
}

func TestReadDrink(t *testing.T) {
	for content, want := range map[string]Drink{
		`{"maker":"TALISKER","name":"SINGLE MALT SCOTCH WHISKY","age":10,"alcohol":"45.8%"}`:       {Maker: "TALISKER", Age: 10, Alcohol: 45.8},
		`{"maker":"BOWMORE","name":"TWELVE YEARS OLD","age":12,"alcohol":40}`:                      {Maker: "BOWMORE", Age: 12, Alcohol: 40},
		`{"maker":"The Sassenach","name":"THE SASSENACH","age":null,"alcohol":42}`:                 {Maker: "The Sassenach", Alcohol: 42},
		`{"maker":"NIKKA","name":"Coffey Malt Whisky","age":null,"alcohol":null}`:                  {Maker: "NIKKA", Name: "Coffey Malt Whisky"},
		`{"maker":"FINLAGGAN","name":"ISLAY SINGLE MALT SCOTCH WHISKY","age":null,"alcohol":40}`:   {Maker: "FINLAGGAN", Name: "Islay", Alcohol: 40},
		`{"maker":"The Ileach","name":"Islay Blended Malt Scotch Whisky","age":null,"alcohol":40}`: {Maker: "The Ileach", Alcohol: 40},
		`{"maker":"Islay","name":"ISLAY","age":null,"alcohol":40}`:                                 {Maker: "Islay", Alcohol: 40},
		`{"maker":null,"name":"Blended Scotch Whisky","age":null,"alcohol":750}`:                   {Name: "Blended Scotch Whisky"},
		`{"maker":null,"name":null,"age":null,"alcohol":17}`:                                       {}, // a bottle without a label
	} {
		srv := httptest.NewServer(completionOf(content, 1600))
		got, err := hosted(srv.URL, &budget{left: 1}).ReadDrink(context.Background(), []byte{0xff})
		srv.Close()
		if err != nil || got != want {
			t.Errorf("%s: %+v, %v", content, got, err)
		}
	}
	// The model on this machine invents percentages.
	if d, err := serve(t, answer(`{"maker":"Gilde","name":"Jul","age":null,"alcohol":39}`)).ReadDrink(context.Background(), []byte{0xff}); err != nil || d != (Drink{Maker: "Gilde", Name: "Jul"}) {
		t.Errorf("%+v, %v", d, err)
	}
}
