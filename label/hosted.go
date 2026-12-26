package label

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Hosted is a paid service on the internet with the same interface as the model server.
type Hosted struct {
	Key    string
	Models []string // the next one is asked only when the one before gave no usable answer
	Effort string   // how long a model may think before it answers. Empty means not at all
	// Take is called before each request, and false means that today's limit is reached. Return gives one back:
	// the service refused the request, so it did no work.
	Take   func() bool
	Return func()
	Left   func() int // what is left of today's limit
}

const (
	hostedTimeout = 15 * time.Second // measured on 2026-12-23: 1.8 at most for the first model, 10.3 for the second
	// The service is left alone after a failure, twice as long each time. At the most, a day of failures is 180 requests.
	hostedPause  = time.Minute
	longestPause = 16 * time.Minute
)

// NewHosted returns a client for a hosted service at baseURL, without "/v1".
func NewHosted(baseURL string, h Hosted) *Client {
	c := New(baseURL)
	c.hosted, c.readTimeout = &h, hostedTimeout
	return c
}

// Room tells whether n questions can be asked at the same time. The model on this machine answers one at a time, so the others
// would wait while their time runs out. A hosted one must have enough left of today's limit for every question to go to every
// model, or one question could take the place of another.
func (c *Client) Room(n int) bool {
	return c.hosted != nil && c.hosted.Left() >= n*len(c.hosted.Models)
}

// askHosted asks the models in turn. The JSON is asked for in words: the forced format of OVH sorts the fields, and that
// made the answers worse. The added sentence was measured with the prompts, so do not reword it without measuring.
func (c *Client) askHosted(ctx context.Context, maxTokens int, schema string, photo []byte, prompt string) (answer string, from Source, err error) {
	fields, err := parseFields(schema)
	if err != nil {
		return "", from, errRequest
	}
	var asked []string
	for _, f := range fields {
		if len(f.enum) > 0 {
			f.name += " (one of: " + strings.Join(f.enum, ", ") + ")"
		}
		asked = append(asked, f.name)
	}
	prompt += " Answer with one JSON object and nothing else, with these keys in this order: " + strings.Join(asked, ", ") + "."

	var unusable error // from a model that did answer
	down := false
	for _, model := range c.hosted.Models {
		if !c.hosted.Take() {
			err, down = fmt.Errorf("%w: the limit of today is reached", ErrUnavailable), true
			break
		}
		var got posted
		got, err = c.post(ctx, map[string]any{
			"model": model, "temperature": 0, "max_tokens": maxTokens, "reasoning_effort": cmp.Or(c.hosted.Effort, "none"), "messages": message(photo, prompt),
		})
		from = Source{Model: model, Raw: got.text}
		if err != nil && ctx.Err() != nil {
			return "", from, err // cancelled, or the time of the caller is up: that says nothing about the service
		}
		switch {
		case err == nil && photo != nil && got.tokens < len(prompt)/3+100:
			// OVH lists the first model for text only, and a model that gets no photo can invent a wine. Measured: the
			// words alone are 102 to 177 tokens, with a photo about 1600.
			err = errors.New("label: the model did not get the photo")
		case err == nil:
			if answer = tidy(got.text, fields); answer != "" {
				c.failures.Store(0)
				return answer, from, nil
			}
			err = errAnswer
		case got.status == http.StatusOK && !errors.Is(err, context.DeadlineExceeded):
		case photo != nil && slices.Contains([]int{http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity}, got.status):
			c.hosted.Return() // this photo is the problem, so it must not wait forever
		default:
			if !errors.Is(err, context.DeadlineExceeded) { // a slow answer can still be on the bill
				c.hosted.Return()
			}
			if !errors.Is(err, ErrUnavailable) {
				err = fmt.Errorf("%w: %v", ErrUnavailable, err)
			}
			down = true
		}
		if !errors.Is(err, ErrUnavailable) {
			unusable = err
		}
		log.Printf("label: %s: %v", model, err) // fixed texts
	}
	if down {
		c.pause.Store(time.Now().Add(min(hostedPause<<min(c.failures.Add(1)-1, 10), longestPause)).UnixNano())
	}
	if unusable != nil { // counts as an attempt, so that one odd photo cannot hold up the others and use up the limit
		return "", from, unusable
	}
	return "", from, err
}

// field is one property of a schema.
type field struct {
	name string
	kind string // "string", "integer", "number" or "array"
	enum []string
}

// parseFields lists the properties in the order of "required", which is the order the model must answer in.
func parseFields(schema string) (fields []field, err error) {
	var s struct {
		Properties map[string]struct {
			Type any
			Enum []any
		}
		Required []string
	}
	if err := json.Unmarshal([]byte(schema), &s); err != nil {
		return nil, err
	}
	for _, name := range s.Required {
		f := field{name: name, kind: "string"}
		switch t := s.Properties[name].Type.(type) {
		case string:
			f.kind = t
		case []any: // ["integer","null"]
			f.kind, _ = t[0].(string)
		}
		for _, v := range s.Properties[name].Enum {
			if v == nil {
				v = "null"
			}
			f.enum = append(f.enum, fmt.Sprint(v))
		}
		fields = append(fields, f)
	}
	return fields, nil
}

// printed is a number as a label shows it: 2021, 13.5%, 11,5 % vol.
var printed = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)\s*(?:%.*)?$`)

// tidy turns the answer of a model without a forced format into the object that the schema describes: without the fence
// or the list around it, and with numbers as numbers. A value of the wrong kind is unknown. Empty means not usable.
func tidy(text string, fields []field) string {
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return ""
	}
	var got map[string]any
	if json.Unmarshal([]byte(text[start:end+1]), &got) != nil {
		return ""
	}
	out := map[string]any{}
	for _, f := range fields {
		value, there := got[f.name]
		if !there {
			return ""
		}
		switch f.kind {
		case "integer", "number":
			if s, ok := value.(string); ok {
				if m := printed.FindStringSubmatch(strings.TrimSpace(s)); m != nil {
					value, _ = strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
				}
			}
			if n, ok := value.(float64); ok && n >= 0 && n < 1e6 && (f.kind == "number" || n == math.Trunc(n)) {
				out[f.name] = n
			}
		case "array":
			list, _ := value.([]any)
			words := []string{}
			for _, v := range list {
				if s, ok := v.(string); ok {
					words = append(words, s)
				}
			}
			out[f.name] = words
		default:
			switch v := value.(type) {
			case string:
				out[f.name] = v
			case float64: // a name can be a year
				out[f.name] = strconv.FormatFloat(v, 'f', -1, 64)
			}
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}
