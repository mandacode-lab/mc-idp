package oauth

import (
	"fmt"
	"net/http"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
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

func (f *ProviderFactory) CreateProvider(provider vo.Provider) (out.OAuthProvider, error) {
	switch provider {
	case vo.ProviderGoogle:
		return NewGoogleOAuthWithClient(f.client), nil
	case vo.ProviderKakao:
		return NewKakaoOAuthWithClient(f.client), nil
	case vo.ProviderNaver:
		return NewNaverOAuthWithClient(f.client), nil
	default:
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}
}
