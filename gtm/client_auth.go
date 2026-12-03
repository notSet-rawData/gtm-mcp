package gtm

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/oauth2"

	"github.com/notSet-rawData/gtm-mcp/auth"
)

// requestAuth reports how the request was authenticated, or "" when it carries
// no usable credentials. It is the single source of truth for both getClient
// and auth_status, so the two can never disagree.
func requestAuth(ctx context.Context) auth.AuthMethod {
	if info := auth.GetTokenInfo(ctx); info != nil && info.GoogleToken != nil {
		return auth.AuthMethodOAuth
	}
	if auth.GetAuthMethod(ctx) == auth.AuthMethodServiceAccount && auth.GetGoogleToken(ctx) != nil {
		return auth.AuthMethodServiceAccount
	}
	return ""
}

// serviceAccountClient builds a GTM client from the Google token that a service
// account produced for this request (HTTP bearer JWT, or the environment in
// stdio mode). Tokens are short-lived and refreshed by the caller, so the client
// is cached only for as long as the token it was built with is valid.
func serviceAccountClient(ctx context.Context) (*Client, error) {
	token := auth.GetGoogleToken(ctx)
	if token == nil {
		return nil, fmt.Errorf("not authenticated - service account token is missing")
	}

	key := "sa:" + token.AccessToken
	if value, ok := clientPool.Load(key); ok {
		if entry, ok := value.(clientEntry); ok && time.Now().Before(entry.expiresAt) {
			return entry.client, nil
		}
		clientPool.Delete(key)
	}

	client, err := NewClient(ctx, oauth2.StaticTokenSource(token), slog.Default())
	if err != nil {
		return nil, err
	}

	clientPool.Store(key, clientEntry{client: client, expiresAt: token.Expiry})
	return client, nil
}
