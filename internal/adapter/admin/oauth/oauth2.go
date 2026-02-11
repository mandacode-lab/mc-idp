package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mandacode-lab/mc-idp/internal/config"
	portoauth "github.com/mandacode-lab/mc-idp/internal/port/admin/oauth"
	"golang.org/x/oauth2"
)

type oauth2Service struct {
	config *config.OAuth2Admin
}

func NewOAuth2Service(cfg *config.OAuth2Admin) portoauth.OAuthService {
	return &oauth2Service{
		config: cfg,
	}
}

func (s *oauth2Service) ExchangeCode(ctx context.Context, code string) (*portoauth.ExchangeCodeResult, error) {
	oauth2Config := &oauth2.Config{
		ClientID:     s.config.ClientID,
		ClientSecret: s.config.ClientSecret,
		RedirectURL:  s.config.RedirectURI,
		Endpoint: oauth2.Endpoint{
			AuthURL:  s.config.AuthorizationURL,
			TokenURL: s.config.TokenURL,
		},
		Scopes: s.config.Scopes,
	}

	token, err := oauth2Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	result := &portoauth.ExchangeCodeResult{
		AccessToken: token.AccessToken,
	}

	if token.RefreshToken != "" {
		result.RefreshToken = &token.RefreshToken
	}

	return result, nil
}

func (s *oauth2Service) GetUserInfo(ctx context.Context, accessToken string) (*portoauth.UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.config.UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status %d", resp.StatusCode)
	}

	var userInfo struct {
		Sub  string  `json:"sub"`
		Name *string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &portoauth.UserInfo{
		Sub:  userInfo.Sub,
		Name: userInfo.Name,
	}, nil
}
