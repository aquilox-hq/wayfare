// This file gets the access token of an OAuth 2.0 client, with the client
// credentials grant (RFC 6749, section 4.4), and keeps it while it lasts.

package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClientPlace says how a client's ID and secret are sent to the token address.
type ClientPlace string

// The ways a client can name itself.
const (
	ClientInHeader ClientPlace = "header" // As HTTP Basic, which every server must take.
	ClientInBody   ClientPlace = "body"   // In the form, which some ask for instead.
)

// OAuth2 is what a client needs to get a token of its own.
type OAuth2 struct {
	TokenURL     string      `json:"tokenUrl" yaml:"tokenurl,omitempty"`
	ClientID     string      `json:"clientId" yaml:"clientid,omitempty"`
	ClientSecret string      `json:"clientSecret" yaml:"clientsecret,omitempty"`
	Scope        string      `json:"scope" yaml:"scope,omitempty"`
	In           ClientPlace `json:"in" yaml:"in,omitempty"`
}

const (
	// maxToken is the most that is read of a token address's answer.
	maxToken = 1 << 20
	// tokenMargin is how long before it expires a token is no longer used, so
	// that it does not run out on the way to the server.
	tokenMargin = 30 * time.Second
)

// tokenKey is what a token was given for. One got without checking the
// server's certificate is never used where the check was asked for.
type tokenKey struct {
	client     OAuth2
	skipVerify bool
}

type keptToken struct {
	value string
	until time.Time
}

// Token returns the access token for a request that signs in with OAuth 2.0:
// the one kept, if it still lasts, and else a new one. The fields must be
// filled in already.
func (s *Sender) Token(ctx context.Context, r Request) (string, error) {
	client := *r.OAuth2
	if failure := unfilled(client.TokenURL, client.ClientID, client.ClientSecret, client.Scope); failure != nil {
		return "", failure
	}
	key := tokenKey{client, r.SkipVerify}
	s.mu.Lock()
	kept, found := s.tokens[key]
	s.mu.Unlock()
	if found && time.Now().Before(kept.until) {
		return kept.value, nil
	}

	// The lock is not held while the server is asked.
	asked := time.Now()
	value, lasts, err := fetchToken(ctx, r)
	if err != nil {
		return "", err
	}
	// A token with no stated life is not kept, as there is no telling when it
	// stops working.
	if lasts > tokenMargin {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.tokens == nil {
			s.tokens = map[tokenKey]keptToken{}
		}
		s.tokens[key] = keptToken{value, asked.Add(lasts - tokenMargin)}
	}
	return value, nil
}

// forgetToken drops a kept token that the server did not accept, so that the
// next send asks for a new one.
func (s *Sender) forgetToken(r Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, tokenKey{*r.OAuth2, r.SkipVerify})
}

// fetchToken asks the token address for a token, and says how long it lasts,
// which is zero if the server does not say.
func fetchToken(ctx context.Context, r Request) (string, time.Duration, error) {
	client := *r.OAuth2
	fail := func(format string, args ...any) (string, time.Duration, error) {
		return "", 0, &Failure{Kind: FailureToken, Title: "Could not get a token", Message: fmt.Sprintf(format, args...)}
	}
	address, err := ParseURL(client.TokenURL)
	if err != nil {
		return fail("The token URL cannot be used: %v.", err)
	}

	form := url.Values{"grant_type": {"client_credentials"}}
	if client.Scope != "" {
		form.Set("scope", client.Scope)
	}
	if client.In == ClientInBody {
		form.Set("client_id", client.ClientID)
		form.Set("client_secret", client.ClientSecret)
	}

	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(r.Timeout)*time.Second)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return fail("The token URL cannot be used: %v.", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if client.In != ClientInBody {
		// The two are encoded before Basic joins them (RFC 6749, section 2.3.1).
		req.SetBasicAuth(url.QueryEscape(client.ClientID), url.QueryEscape(client.ClientSecret))
	}

	transport := newTransport(r.SkipVerify)
	transport.DisableKeepAlives = true
	// A redirect is not followed, as it could take the secret anywhere.
	asker := &http.Client{Transport: guard(r, transport), CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := asker.Do(req)
	if err != nil {
		failure := explain(ctx, err, r.Timeout)
		if failure.Kind != FailureRefused {
			failure.Kind, failure.Title = FailureToken, "Could not get a token"
		}
		return "", 0, failure
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxToken))
	if err != nil {
		return fail("The answer of the token URL was cut short.")
	}

	var answer struct {
		AccessToken string      `json:"access_token"`
		TokenType   string      `json:"token_type"`
		ExpiresIn   json.Number `json:"expires_in"`
		Error       string      `json:"error"`
		Description string      `json:"error_description"`
	}
	// An answer that is not JSON leaves the fields empty, which is said below.
	unreadable := json.Unmarshal(data, &answer) != nil
	switch {
	case answer.Error != "":
		return fail("The server refused: %s.", strings.TrimSuffix(strings.TrimSpace(answer.Error+" "+answer.Description), "."))
	case res.StatusCode != http.StatusOK:
		return fail("The token URL answered %s.", res.Status)
	case unreadable || answer.AccessToken == "":
		return fail("The answer of the token URL holds no access token.")
	case answer.TokenType != "" && !strings.EqualFold(answer.TokenType, "bearer"):
		return fail("The server gave a %q token, and only bearer tokens can be sent.", answer.TokenType)
	}
	seconds, err := answer.ExpiresIn.Int64()
	if err != nil {
		seconds = 0 // It did not say, or not in whole seconds.
	}
	return answer.AccessToken, time.Duration(seconds) * time.Second, nil
}
