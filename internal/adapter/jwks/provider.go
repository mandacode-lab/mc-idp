package jwks

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type JWKSProvider struct {
	client  *http.Client
	jwksURL string
	jwks    jwk.Set
	mu      sync.RWMutex
}

func NewJWKSProvider(client *http.Client, jwksURL string) out.JWKSProvider {
	p := &JWKSProvider{
		client:  client,
		jwksURL: jwksURL,
	}

	// Fetch JWKS at initialization
	if err := p.RefreshKeySet(context.Background()); err != nil {
		// Log error but don't fail initialization
		// JWKS will be fetched on first use
		fmt.Printf("Warning: failed to fetch JWKS at initialization from %s: %v\n", jwksURL, err)
	}

	return p
}

func (p *JWKSProvider) GetKeySet(ctx context.Context) (jwk.Set, error) {
	p.mu.RLock()
	keySet := p.jwks
	p.mu.RUnlock()

	// If JWKS is not cached, fetch it
	if keySet == nil {
		if err := p.RefreshKeySet(ctx); err != nil {
			return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
		}
		p.mu.RLock()
		keySet = p.jwks
		p.mu.RUnlock()
	}

	return keySet, nil
}

func (p *JWKSProvider) RefreshKeySet(ctx context.Context) error {
	keySet, err := jwk.Fetch(ctx, p.jwksURL, jwk.WithHTTPClient(p.client))
	if err != nil {
		return fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	p.mu.Lock()
	p.jwks = keySet
	p.mu.Unlock()

	return nil
}
