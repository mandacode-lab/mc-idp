package oidc

import "github.com/mandacode-com/mandacode-idp/internal/service"

var _ service.OIDCAuthService = (*Service)(nil)

type Service struct {
}

// CompleteAuth implements [service.OIDCAuthService].
func (s *Service) CompleteAuth(cmd service.CompleteOIDCAuthCmd) (*service.CompleteOIDCAuthResult, error) {
	panic("unimplemented")
}

// InitializeAuth implements [service.OIDCAuthService].
func (s *Service) InitializeAuth(cmd service.InitOIDCAuthCmd) (*service.InitOIDCAuthResult, error) {
	panic("unimplemented")
}

func NewService() *Service {
	return &Service{}
}
