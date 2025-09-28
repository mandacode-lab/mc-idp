package oauth

import (
	"fmt"
	"net/http"

	"github.com/mandacode-com/mandacode-idp/configs"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type ProviderFactory struct {
	client       *http.Client
	oauthConfigs configs.OAuthConfigs
}

func NewProviderFactory(oauthConfigs configs.OAuthConfigs) *ProviderFactory {
	return &ProviderFactory{
		client:       &http.Client{},
		oauthConfigs: oauthConfigs,
	}
}

func NewProviderFactoryWithClient(client *http.Client, oauthConfigs configs.OAuthConfigs) *ProviderFactory {
	return &ProviderFactory{
		client:       client,
		oauthConfigs: oauthConfigs,
	}
}

func (f *ProviderFactory) CreateProvider(provider vo.Provider) (out.OAuthProvider, error) {
	switch provider {
	case vo.ProviderGoogle:
		return NewGoogleOAuthWithClient(f.client, f.oauthConfigs.Google), nil
	case vo.ProviderKakao:
		return NewKakaoOAuthWithClient(f.client, f.oauthConfigs.Kakao), nil
	case vo.ProviderNaver:
		return NewNaverOAuthWithClient(f.client, f.oauthConfigs.Naver), nil
	default:
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}
}
