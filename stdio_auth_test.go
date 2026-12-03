package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"

	"github.com/notSet-rawData/gtm-mcp/auth"
)

type fakeProvider struct {
	token *oauth2.Token
	err   error
	calls int
}

func (f *fakeProvider) GoogleToken(context.Context) (*oauth2.Token, error) {
	f.calls++
	return f.token, f.err
}

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// run pushes one MCP method through the middleware and returns the context the
// next handler received.
func run(t *testing.T, p tokenProvider, method string) context.Context {
	t.Helper()
	var seen context.Context
	next := func(ctx context.Context, _ string, _ mcp.Request) (mcp.Result, error) {
		seen = ctx
		return nil, nil
	}
	handler := stdioServiceAccountMiddleware(p, quietLogger())(next)
	if _, err := handler(context.Background(), method, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return seen
}

func TestStdioMiddleware_InjectsTokenForToolCalls(t *testing.T) {
	p := &fakeProvider{token: &oauth2.Token{AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}}

	for _, method := range []string{"tools/call", "prompts/get", "resources/read"} {
		ctx := run(t, p, method)
		if got := auth.GetAuthMethod(ctx); got != auth.AuthMethodServiceAccount {
			t.Fatalf("%s: auth method = %q, want service_account", method, got)
		}
		if tok := auth.GetGoogleToken(ctx); tok == nil || tok.AccessToken != "tok" {
			t.Fatalf("%s: google token not injected", method)
		}
	}
}

func TestStdioMiddleware_SkipsMethodsThatDoNotCallGoogle(t *testing.T) {
	p := &fakeProvider{token: &oauth2.Token{AccessToken: "tok"}}

	for _, method := range []string{"initialize", "ping", "tools/list", "prompts/list", "resources/list"} {
		ctx := run(t, p, method)
		if auth.GetGoogleToken(ctx) != nil {
			t.Fatalf("%s: token must not be fetched or injected", method)
		}
	}
	if p.calls != 0 {
		t.Fatalf("provider called %d times for methods that never reach Google", p.calls)
	}
}

func TestStdioMiddleware_ProviderErrorLeavesRequestUnauthenticated(t *testing.T) {
	p := &fakeProvider{err: errors.New("token endpoint down")}

	ctx := run(t, p, "tools/call")
	if auth.GetGoogleToken(ctx) != nil || auth.GetAuthMethod(ctx) != "" {
		t.Fatal("a failed token fetch must not leave partial credentials in the context")
	}
}

func TestConfigureStdioAuth_NoCredentialsStillStarts(t *testing.T) {
	t.Setenv("GTM_SA_KEY_JSON", "")
	t.Setenv("GTM_SA_KEY_FILE", "")

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	if err := configureStdioAuth(server, nil, quietLogger()); err != nil {
		t.Fatalf("missing credentials must not stop the server: %v", err)
	}
}

func TestConfigureStdioAuth_BadKeyFailsFast(t *testing.T) {
	t.Setenv("GTM_SA_KEY_JSON", `{"type":"service_account"}`)
	t.Setenv("GTM_SA_KEY_FILE", "")

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	if err := configureStdioAuth(server, nil, quietLogger()); err == nil {
		t.Fatal("an invalid service account key must be reported at startup")
	}
}
