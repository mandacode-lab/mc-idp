package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetProvider(ctx context.Context, input service.GetProviderCmd) (*service.GetProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("provider not found")
	}

	return &service.GetProviderResult{
		Provider: p,
	}, nil
}
