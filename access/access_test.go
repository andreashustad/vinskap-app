package access

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const audience = "aud-of-this-app"

func part(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func signed(key *rsa.PrivateKey, header, claims map[string]any) string {
	text := part(header) + "." + part(claims)
	sum := sha256.Sum256([]byte(text))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	return text + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func newKey(t *testing.T) *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func jwk(id string, key *rsa.PrivateKey) map[string]any {
	return map[string]any{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": id,
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}
}

func TestCheck(t *testing.T) {
	key, other := newKey(t), newKey(t)
	keys := []any{jwk("one", key)}
	down, fetched := false, 0
	team := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down || r.URL.Path != "/cdn-cgi/access/certs" {
			http.NotFound(w, r)
			return
		}
		fetched++
		json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	defer team.Close()
	v := newVerifier(context.Background(), team.URL+"/", audience, 0) // 0: ask for the keys each time

	until := time.Now().Add(time.Hour)
	claims := func(change map[string]any) map[string]any {
		c := map[string]any{"iss": team.URL, "aud": []string{audience}, "email": "a@example.com", "type": "app",
			"iat": time.Now().Unix(), "nbf": time.Now().Unix(), "exp": until.Unix()}
		for k, x := range change {
			if c[k] = x; x == nil {
				delete(c, k)
			}
		}
		return c
	}
	rs := map[string]any{"alg": "RS256", "kid": "one"}
	good := signed(key, rs, claims(nil))
	email, end, err := v.Check(context.Background(), good)
	if err != nil || email != "a@example.com" || end.Unix() != until.Unix() {
		t.Fatal(email, end, err)
	}

	// A server that takes any algorithm can be tricked into using the public key as a shared secret.
	text := part(map[string]any{"alg": "HS256", "kid": "one"}) + "." + part(claims(nil))
	mac := hmac.New(sha256.New, key.N.Bytes())
	mac.Write([]byte(text))
	halves := strings.Split(good, ".")
	for name, token := range map[string]string{
		"nothing":             "",
		"not a token":         "a.b.c",
		"another key":         signed(other, rs, claims(nil)),
		"an unknown key":      signed(other, map[string]any{"alg": "RS256", "kid": "two"}, claims(nil)),
		"no signature":        halves[0] + "." + halves[1] + ".",
		"changed text":        halves[0] + "." + part(claims(map[string]any{"email": "evil@example.com"})) + "." + halves[2],
		"algorithm none":      part(map[string]any{"alg": "none"}) + "." + part(claims(nil)) + ".",
		"algorithm HS256":     text + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)),
		"another application": signed(key, rs, claims(map[string]any{"aud": []string{"other"}})),
		"no application":      signed(key, rs, claims(map[string]any{"aud": nil})),
		"another team":        signed(key, rs, claims(map[string]any{"iss": "https://evil.cloudflareaccess.com"})),
		"expired":             signed(key, rs, claims(map[string]any{"exp": time.Now().Add(-time.Minute).Unix()})),
		"never expires":       signed(key, rs, claims(map[string]any{"exp": nil})),
		"not valid yet":       signed(key, rs, claims(map[string]any{"nbf": time.Now().Add(time.Hour).Unix()})),
		"a service token":     signed(key, rs, claims(map[string]any{"email": nil, "common_name": "robot"})),
	} {
		if email, _, err := v.Check(context.Background(), token); err != ErrRefused || email != "" {
			t.Errorf("%s: %q, %v", name, email, err)
		}
	}

	// A flood of forged logins is not passed on to Cloudflare, and does not lock out the real ones.
	patient := New(context.Background(), team.URL, audience)
	fetched = 0
	for range 50 {
		if _, _, err := patient.Check(context.Background(), signed(other, rs, claims(nil))); err != ErrRefused {
			t.Fatal(err)
		}
	}
	if _, _, err := patient.Check(context.Background(), good); err != nil || fetched != 1 {
		t.Errorf("after a flood: %v, the keys were fetched %d times", err, fetched)
	}

	// Cloudflare changes its keys every few weeks. The new one is fetched when it first turns up.
	keys = append(keys, jwk("two", other))
	if _, _, err := v.Check(context.Background(), signed(other, map[string]any{"alg": "RS256", "kid": "two"}, claims(nil))); err != nil {
		t.Error("after a change of keys:", err)
	}
	// Without the keys nobody comes in.
	down = true
	if _, _, err := New(context.Background(), team.URL, audience).Check(context.Background(), good); err != ErrRefused {
		t.Error("without keys:", err)
	}
}
