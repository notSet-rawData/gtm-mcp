package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"

	"github.com/notSet-rawData/gtm-mcp/auth"
	"github.com/notSet-rawData/gtm-mcp/auth/serviceauth"
)

// tokenProvider is satisfied by *serviceauth.Provider.
type tokenProvider interface {
	GoogleToken(ctx context.Context) (*oauth2.Token, error)
}

// configureStdioAuth wires service-account authentication into the stdio transport.
//
// The MCP authorization spec says servers on the stdio transport should NOT run
// the OAuth flow and should read credentials from the environment instead, so
// that is what this does: GTM_SA_KEY_FILE or GTM_SA_KEY_JSON (plus GTM_SA_SUBJECT
// for domain-wide delegation). Without credentials the server still starts, so
// clients can list tools, and auth_status explains what is missing.
func configureStdioAuth(server *mcp.Server, scopes []string, logger *slog.Logger) error {
	provider, err := serviceauth.NewProviderFromEnv(scopes, logger)
	if err != nil {
		return fmt.Errorf("invalid service account configuration: %w", err)
	}
	if provider == nil {
		logger.Warn("stdio mode without credentials: GTM tools will fail until GTM_SA_KEY_FILE or GTM_SA_KEY_JSON is set")
		return nil
	}

	// Fail fast: a bad key should stop the server at startup with a clear message
	// on stderr, not surface as an opaque error on the first tool call.
	if err := provider.Validate(context.Background()); err != nil {
		return err
	}

	server.AddReceivingMiddleware(stdioServiceAccountMiddleware(provider, logger))
	logger.Info("stdio mode authenticated with service account",
		"service_account", provider.Email(),
		"mode", string(provider.Mode()),
	)
	return nil
}

// stdioServiceAccountMiddleware attaches a fresh Google access token to every
// request that can reach the GTM API. The provider caches and refreshes tokens,
// so this is cheap after the first call.
func stdioServiceAccountMiddleware(provider tokenProvider, logger *slog.Logger) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if callsGoogle(method) {
				// Background context on purpose: the provider keeps its token source
				// across requests and must not be tied to a single request's lifetime.
				token, err := provider.GoogleToken(context.Background())
				if err != nil {
					// Detail goes to the log; the client only sees the generic
					// "not authenticated" error from the tool layer.
					logger.Error("could not obtain service account token", "error", err)
				} else {
					ctx = auth.WithServiceAccountToken(ctx, token)
				}
			}
			return next(ctx, method, req)
		}
	}
}

// callsGoogle reports whether an MCP method can end up calling the GTM API.
func callsGoogle(method string) bool {
	switch method {
	case "tools/call", "prompts/get", "resources/read":
		return true
	}
	return false
}
