package adminauth

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mandacode-lab/mc-idp/internal/config"
)

type InitAdminAuthResult struct {
	AuthorizationURL string
}

type InitAdminAuthService interface {
	Execute(ctx context.Context) (*InitAdminAuthResult, error)
}

type initAdminAuthService struct {
	config *config.OAuth2Admin
}

func NewInitAdminAuthService(cfg *config.OAuth2Admin) InitAdminAuthService {
	return &initAdminAuthService{
		config: cfg,
	}
}

func (s *initAdminAuthService) Execute(ctx context.Context) (*InitAdminAuthResult, error) {
	// Build authorization URL
	authURL := fmt.Sprintf("%s?response_type=code&client_id=%s&redirect_uri=%s&scope=%s",
		s.config.AuthorizationURL,
		s.config.ClientID,
		url.QueryEscape(s.config.RedirectURI),
		url.QueryEscape(joinScopes(s.config.Scopes)),
	)

	return &InitAdminAuthResult{
		AuthorizationURL: authURL,
	}, nil
}

func joinScopes(scopes []string) string {
	var result strings.Builder
	for i, s := range scopes {
		if i > 0 {
			result.WriteString(" ")
		}
		result.WriteString(s)
	}
	return result.String()
}
