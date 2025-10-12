package out

import (
	"context"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

// JWKSProvider provides access to JSON Web Key Sets for token verification
type JWKSProvider interface {
	// GetKeySet returns the cached JWKS or fetches it if not available
	GetKeySet(ctx context.Context) (jwk.Set, error)

	// RefreshKeySet forces a refresh of the JWKS from the provider
	RefreshKeySet(ctx context.Context) error
}
