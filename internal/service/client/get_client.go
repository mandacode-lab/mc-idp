package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetClient implements [service.ClientService].
func (s *Service) GetClient(ctx context.Context, input service.GetClientCmd) (*service.GetClientResult, error) {
	c, err := s.clientRepo.FindByClientID(ctx, input.ClientID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return nil, merr.New(merr.ErrNotFound, "client not found", nil)
	}

	return &service.GetClientResult{
		ClientView: service.ClientView{
			PoolID:    c.PoolID(),
			Name:      c.Name(),
			ClientID:  c.ClientID(),
			Audiences: c.Audiences(),
			CreatedAt: c.CreatedAt(),
			UpdatedAt: c.UpdatedAt(),
		},
	}, nil
}
