// Package auth implements the interactive OAuth 2.0 authorization-code flow
// (with PKCE) used by `eds login --auth-type token` to obtain an access token
// without a static API key.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/cloud-ru/evolution-devservices-cli/internal/config"
	"github.com/google/uuid"
)

const (
	// ClientID is the OAuth client id registered for the CLI.
	ClientID = "evolution-devservices-cli"
	// Scope is requested during the authorization-code flow.
	Scope = "openid"
	// loginTimeout bounds the whole interactive flow (browser + callback).
	loginTimeout = 3 * time.Minute
)

// Tokens is a successful response from the token endpoint.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// ExpiresAt returns the absolute expiry time implied by ExpiresIn.
func (t *Tokens) ExpiresAt() time.Time {
	return time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
}

type oauthError struct {
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

// Login runs the OAuth 2.0 authorization-code flow with PKCE: it starts a
// loopback HTTP server for the redirect, opens the user's browser and waits
// for the callback, then exchanges the code for tokens.
//
// issuer is the IAM base URL; it is normalized so a trailing slash cannot
// produce double slashes in the endpoint paths. Interactive prompts are
// written to out so callers can keep stdout clean for machine-readable
// output.
func Login(ctx context.Context, issuer string, out io.Writer) (*Tokens, error) {
	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()
	issuer = config.NormalizeIssuer(issuer)

	verifier, err := randToken(32)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	state := uuid.NewString()
	nonce := uuid.NewString()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen loopback: %w", err)
	}
	defer ln.Close()

	redirectURI := "http://" + ln.Addr().String() + "/callback"

	type result struct {
		code string
		err  error
	}
	resCh := make(chan result, 1)
	// send keeps the callback handler from blocking if it is hit more than
	// once (the first result wins).
	send := func(r result) {
		select {
		case resCh <- r:
		default:
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		if e := q.Get("error"); e != "" {
			send(result{err: fmt.Errorf("%s: %s", e, q.Get("error_description"))})
			http.Error(w, "Login failed, return to the terminal", http.StatusBadRequest)
			return
		}
		if q.Get("state") != state {
			send(result{err: errors.New("state mismatch (possible CSRF substitution of the callback)")})
			http.Error(w, "Invalid state", http.StatusBadRequest)
			return
		}
		code := q.Get("code")
		if code == "" {
			send(result{err: errors.New("no code in callback")})
			http.Error(w, "No code", http.StatusBadRequest)
			return
		}

		send(result{code: code})
		fmt.Fprintln(w, "Done, you can close this tab and return to the terminal.")
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer shutdownCancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	q := url.Values{
		"client_id":             {ClientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {Scope},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	authURL := issuer + "/openid/auth?" + q.Encode()

	fmt.Fprintf(out, "Open this URL in your browser:\n%s\n", authURL)
	if err := openBrowser(authURL); err != nil {
		fmt.Fprintf(out, "Could not open the browser automatically: %v\n", err)
	}

	var code string
	select {
	case r := <-resCh:
		if r.err != nil {
			return nil, r.err
		}
		code = r.code
	case <-ctx.Done():
		return nil, errors.New("timeout: login was not completed within 3 minutes")
	}

	tok, err := exchange(ctx, issuer, ClientID, code, verifier, redirectURI)
	if err != nil {
		return nil, err
	}
	if tok.IDToken != "" {
		if err := verifyNonce(tok.IDToken, nonce); err != nil {
			return nil, fmt.Errorf("id token: %w", err)
		}
	}
	return tok, nil
}

// verifyNonce checks the nonce claim of the ID token against the value sent
// in the authorization request. The token is read directly from the
// TLS-authenticated token endpoint, so this is a consistency check for that
// request rather than full OIDC signature validation.
func verifyNonce(idToken, nonce string) error {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return errors.New("malformed id_token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("decode id_token payload: %w", err)
	}
	var claims struct {
		Nonce string `json:"nonce"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return fmt.Errorf("parse id_token claims: %w", err)
	}
	if claims.Nonce != nonce {
		return errors.New("nonce mismatch in id_token")
	}
	return nil
}

func exchange(ctx context.Context, issuer, clientID, code, verifier, redirectURI string) (*Tokens, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"code_verifier": {verifier},
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
	}
	return postToken(ctx, issuer, form)
}

// Refresh exchanges a refresh token for a new access token using the OAuth
// 2.0 refresh_token grant. The returned Tokens may carry a rotated refresh
// token; callers should keep the old one when RefreshToken is empty.
func Refresh(ctx context.Context, issuer, refreshToken string) (*Tokens, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {ClientID},
	}
	return postToken(ctx, issuer, form)
}

// postToken posts an OAuth token request and decodes the response. It is the
// single place that knows the token endpoint URL and response shape, shared by
// the authorization-code and refresh-token grants.
func postToken(ctx context.Context, issuer string, form url.Values) (*Tokens, error) {
	issuer = config.NormalizeIssuer(issuer)
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		issuer+"/openid/token",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var e oauthError
		if json.Unmarshal(body, &e) == nil && e.Error != "" {
			return nil, fmt.Errorf("token endpoint: %s (%s)", e.Error, e.Description)
		}
		return nil, fmt.Errorf("token endpoint: HTTP %d: %s", resp.StatusCode, body)
	}

	var tok Tokens
	if err := json.Unmarshal(body, &tok); err != nil {
		return nil, fmt.Errorf("parse token response: %w", err)
	}
	if tok.AccessToken == "" {
		return nil, errors.New("empty access_token in response")
	}
	if tok.TokenType != "" && !strings.EqualFold(tok.TokenType, "bearer") {
		return nil, fmt.Errorf("unsupported token_type %q (expected bearer)", tok.TokenType)
	}
	if tok.ExpiresIn <= 0 {
		return nil, errors.New("invalid or missing expires_in in token response")
	}

	return &tok, nil
}

func randToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowser(u string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", u).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	default:
		return exec.Command("xdg-open", u).Start()
	}
}
