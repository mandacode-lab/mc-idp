package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeleteClient implements [service.ClientService].
func (s *Service) DeleteClient(ctx context.Context, input service.DeleteClientCmd) error {
	c, err := s.clientRepo.FindByClientID(ctx, input.ClientID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return merr.New(merr.ErrNotFound, "client not found", nil)
	}

	if err := s.clientRepo.Delete(ctx, c.ClientID()); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete client", err)
	}

	return nil
}
