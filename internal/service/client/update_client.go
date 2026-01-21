package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// UpdateClient implements [service.ClientService].
func (s *Service) UpdateClient(ctx context.Context, input service.UpdateClientCmd) error {
	c, err := s.clientRepo.FindByID(ctx, input.ID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return merr.New(merr.ErrNotFound, "client not found", nil)
	}

	// Update fields if provided
	if input.Name != nil {
		c.UpdateName(*input.Name)
	}
	if input.Audiences != nil {
		c.UpdateAudiences(*input.Audiences)
	}

	if err := s.clientRepo.Update(ctx, c); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update client", err)
	}

	return nil
}
