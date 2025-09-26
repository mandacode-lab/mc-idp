package oauth

import (
	"fmt"
	"net/http"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type ProviderFactory struct {
	client *http.Client
}

func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{
		client: &http.Client{},
	}
}

func NewProviderFactoryWithClient(client *http.Client) *ProviderFactory {
	return &ProviderFactory{
		client: client,
	}
}

func (f *ProviderFactory) CreateProvider(provider sharedval.Provider) (out.OAuthProvider, error) {
	switch provider {
	case sharedval.ProviderGoogle:
		return NewGoogleOAuthWithClient(f.client), nil
	case sharedval.ProviderKakao:
		return NewKakaoOAuthWithClient(f.client), nil
	case sharedval.ProviderNaver:
		return NewNaverOAuthWithClient(f.client), nil
	default:
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}
}
