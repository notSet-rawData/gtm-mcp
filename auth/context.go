package auth

import (
	"context"

	"golang.org/x/oauth2"
)

// WithServiceAccountToken returns a context that carries a Google access token
// obtained through a service account. The HTTP middleware and the stdio
// transport both use it, so the tool layer sees one shape of context no matter
// how the request arrived.
func WithServiceAccountToken(ctx context.Context, token *oauth2.Token) context.Context {
	ctx = context.WithValue(ctx, GoogleTokenKey, token)
	return context.WithValue(ctx, AuthMethodKey, AuthMethodServiceAccount)
}
