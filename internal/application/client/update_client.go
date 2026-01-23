package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateClientCmd struct {
	ID        client.ClientInternalID
	Name      *client.ClientName
	Audiences *[]domain.Audience
}

type UpdateClientService interface {
	Execute(ctx context.Context, cmd UpdateClientCmd) error
}

type updateClientService struct {
	clientRepo repo.ClientRepository
}

func NewUpdateClientService(clientRepo repo.ClientRepository) UpdateClientService {
	return &updateClientService{
		clientRepo: clientRepo,
	}
}

var _ UpdateClientService = (*updateClientService)(nil)

func (s *updateClientService) Execute(ctx context.Context, cmd UpdateClientCmd) error {
	c, err := s.clientRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return merr.New(merr.ErrNotFound, "client not found", nil)
	}

	// Update fields if provided
	if cmd.Name != nil {
		c.UpdateName(*cmd.Name)
	}
	if cmd.Audiences != nil {
		c.UpdateAudiences(*cmd.Audiences)
	}

	if err := s.clientRepo.Update(ctx, c); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update client", err)
	}

	return nil
}
