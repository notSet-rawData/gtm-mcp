package gtm

import (
	"context"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/notSet-rawData/gtm-mcp/auth"
)

// serviceAccountCtx builds the same context the HTTP middleware (and the stdio
// middleware) produce for a service-account request: a Google token plus the
// auth method, and no interactive OAuth TokenInfo.
func serviceAccountCtx() context.Context {
	token := &oauth2.Token{AccessToken: "sa-access-token", Expiry: time.Now().Add(time.Hour)}
	ctx := context.WithValue(context.Background(), auth.GoogleTokenKey, token)
	return context.WithValue(ctx, auth.AuthMethodKey, auth.AuthMethodServiceAccount)
}

func TestGetClient_WithoutAuthFails(t *testing.T) {
	_, err := getClient(context.Background())
	if err == nil || !strings.Contains(err.Error(), "not authenticated") {
		t.Fatalf("expected a 'not authenticated' error, got %v", err)
	}
}

func TestGetClient_ServiceAccountToken(t *testing.T) {
	client, err := getClient(serviceAccountCtx())
	if err != nil {
		t.Fatalf("a service-account context must yield a client, got error: %v", err)
	}
	if client == nil || client.Service == nil {
		t.Fatal("expected a usable GTM client")
	}
}

func TestAuthStatus(t *testing.T) {
	cases := []struct {
		name       string
		ctx        context.Context
		wantAuth   bool
		wantMethod string
	}{
		{"no credentials", context.Background(), false, ""},
		{"service account", serviceAccountCtx(), true, "service_account"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, out, err := routeAuthStatus(tc.ctx, GatewayInput{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			status, ok := out.(AuthStatusOutput)
			if !ok {
				t.Fatalf("unexpected output type %T", out)
			}
			if status.Authenticated != tc.wantAuth {
				t.Fatalf("Authenticated = %v, want %v (message: %q)", status.Authenticated, tc.wantAuth, status.Message)
			}
			if status.Method != tc.wantMethod {
				t.Fatalf("Method = %q, want %q", status.Method, tc.wantMethod)
			}
		})
	}
}
