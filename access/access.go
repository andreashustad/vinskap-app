// Package access checks the signed login that Cloudflare Access puts on every request it lets through.
// It follows the Go example in Cloudflare's own documentation ("Validate JWTs"), with the library that is used there.
package access

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Header carries the login. The cookie with the same content is not used: Cloudflare says that it may be missing.
const Header = "Cf-Access-Jwt-Assertion"

// ErrRefused is the only error. What was wrong with a login is not for the visitor, and a token is never logged.
var ErrRefused = errors.New("access: the login is not valid")

type Verifier struct {
	tokens *oidc.IDTokenVerifier
}

// New checks logins for one application. team is "https://<team>.cloudflareaccess.com" and audience the AUD tag of the
// application. The public keys are fetched when they are needed and again when Cloudflare changes them.
func New(ctx context.Context, team, audience string) *Verifier {
	return newVerifier(ctx, team, audience, time.Minute)
}

func newVerifier(ctx context.Context, team, audience string, keep time.Duration) *Verifier {
	team = strings.TrimRight(team, "/")
	client := &http.Client{Timeout: 10 * time.Second, Transport: &patient{keep: keep}}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(ctx, client), team+"/cdn-cgi/access/certs")
	return &Verifier{oidc.NewVerifier(team, keys, &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{oidc.RS256}})}
}

// patient gives the same answer again for a while. The library fetches the keys for every token with an unknown or wrong
// signature, so without this a flood of forged logins becomes a flood of requests to Cloudflare. The price is that a key
// that Cloudflare just started to use is refused for up to that long. They publish the next one well before.
type patient struct {
	keep time.Duration
	mu   sync.Mutex
	at   time.Time
	body []byte
}

func (p *patient) RoundTrip(r *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.body == nil || time.Since(p.at) >= p.keep {
		res, err := http.DefaultTransport.RoundTrip(r)
		if err != nil || res.StatusCode != http.StatusOK {
			return res, err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		if err != nil {
			return nil, err
		}
		p.at, p.body = time.Now(), body
	}
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Request: r,
		Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(p.body)), ContentLength: int64(len(p.body))}, nil
}

// Check returns the address of the person who logged in and when the login ends. The library checks the signature, the
// issuer, the audience and the times.
func (v *Verifier) Check(ctx context.Context, token string) (email string, until time.Time, err error) {
	t, err := v.tokens.Verify(ctx, token)
	if err != nil {
		return "", time.Time{}, ErrRefused
	}
	// A service token has no address. It is not a person, so it gets nothing.
	var claims struct {
		Email string `json:"email"`
	}
	if t.Claims(&claims) != nil || claims.Email == "" {
		return "", time.Time{}, ErrRefused
	}
	return claims.Email, t.Expiry, nil
}
