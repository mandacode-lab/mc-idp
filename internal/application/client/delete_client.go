package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteClientCmd struct {
	ClientID client.ClientID
}

type DeleteClientService interface {
	Execute(ctx context.Context, cmd DeleteClientCmd) error
}

type deleteClientService struct {
	clientRepo repo.ClientRepository
}

func NewDeleteClientService(clientRepo repo.ClientRepository) DeleteClientService {
	return &deleteClientService{
		clientRepo: clientRepo,
	}
}

var _ DeleteClientService = (*deleteClientService)(nil)

func (s *deleteClientService) Execute(ctx context.Context, cmd DeleteClientCmd) error {
	c, err := s.clientRepo.FindByClientID(ctx, cmd.ClientID)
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
