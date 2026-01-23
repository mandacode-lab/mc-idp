package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListClientsCmd struct {
	PoolID       *pool.PoolID
	NameContains *string
	Limit        int
	Offset       int
}

type ListClientsResult struct {
	Clients []ClientView
	Total   int
}

type ListClientsService interface {
	Execute(ctx context.Context, cmd ListClientsCmd) (*ListClientsResult, error)
}

type listClientsService struct {
	clientRepo repo.ClientRepository
}

func NewListClientsService(clientRepo repo.ClientRepository) ListClientsService {
	return &listClientsService{
		clientRepo: clientRepo,
	}
}

var _ ListClientsService = (*listClientsService)(nil)

func (s *listClientsService) Execute(ctx context.Context, cmd ListClientsCmd) (*ListClientsResult, error) {
	clients, err := s.clientRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       cmd.PoolID,
		NameContains: cmd.NameContains,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list clients", err)
	}

	return &ListClientsResult{
		Clients: NewClientSliceFromDomain(clients),
		Total:   len(clients),
	}, nil
}
