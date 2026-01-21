package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListClients implements [service.ClientService].
func (s *Service) ListClients(ctx context.Context, input service.ListClientsCmd) (*service.ListClientsResult, error) {
	clients, err := s.clientRepo.List(ctx, repo.ListOptions{
		Limit:  input.Limit,
		Offset: input.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       input.PoolID,
		NameContains: input.NameContains,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list clients", err)
	}

	clientViews := make([]service.ClientView, len(clients))
	for i, c := range clients {
		clientViews[i] = service.ClientView{
			PoolID:    c.PoolID(),
			Name:      c.Name(),
			ClientID:  c.ClientID(),
			Audiences: c.Audiences(),
			CreatedAt: c.CreatedAt(),
			UpdatedAt: c.UpdatedAt(),
		}
	}

	return &service.ListClientsResult{
		Clients: clientViews,
		Total:   len(clientViews),
	}, nil
}
