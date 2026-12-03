package gtm

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/notSet-rawData/gtm-mcp/auth"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterTools(server *mcp.Server) {
	registerGateway(server)

	RegisterResources(server)

	RegisterPrompts(server)
}

type clientEntry struct {
	client    *Client
	expiresAt time.Time
}

var clientPool sync.Map

func init() {
	go func() {
		for {
			time.Sleep(10 * time.Minute)
			now := time.Now()
			clientPool.Range(func(key, value any) bool {
				if entry, ok := value.(clientEntry); ok {
					if now.After(entry.expiresAt) {
						clientPool.Delete(key)
					}
				}
				return true
			})
		}
	}()
}

// getClient creates a GTM client from the request context. Interactive OAuth
// sessions get auto-refreshing tokens; service accounts get the token that was
// minted for the request (see serviceAccountClient).
func getClient(ctx context.Context) (*Client, error) {
	switch requestAuth(ctx) {
	case auth.AuthMethodOAuth:
		return oauthClient(ctx)
	case auth.AuthMethodServiceAccount:
		return serviceAccountClient(ctx)
	default:
		return nil, fmt.Errorf("not authenticated - please authenticate with Google first")
	}
}

func oauthClient(ctx context.Context) (*Client, error) {
	tokenInfo := auth.GetTokenInfo(ctx)

	if value, ok := clientPool.Load(tokenInfo.AccessToken); ok {
		if entry, ok := value.(clientEntry); ok && time.Now().Before(entry.expiresAt) {
			return entry.client, nil
		}
		clientPool.Delete(tokenInfo.AccessToken)
	}

	store := auth.GetTokenStore(ctx)
	google := auth.GetGoogleProvider(ctx)
	if google == nil {
		return nil, fmt.Errorf("not authenticated - OAuth provider is not configured")
	}

	var tokenSource = auth.NewAutoRefreshTokenSource(
		store,
		tokenInfo.AccessToken,
		google.Config(),
		tokenInfo.GoogleToken,
	)

	client, err := NewClient(ctx, tokenSource, slog.Default())
	if err != nil {
		return nil, err
	}

	clientPool.Store(tokenInfo.AccessToken, clientEntry{
		client:    client,
		expiresAt: tokenInfo.ExpiresAt,
	})

	return client, nil
}
