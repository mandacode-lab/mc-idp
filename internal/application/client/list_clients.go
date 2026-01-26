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
	poolRepo   repo.PoolRepository
}

func NewListClientsService(clientRepo repo.ClientRepository, poolRepo repo.PoolRepository) ListClientsService {
	return &listClientsService{
		clientRepo: clientRepo,
		poolRepo:   poolRepo,
	}
}

var _ ListClientsService = (*listClientsService)(nil)

func (s *listClientsService) Execute(ctx context.Context, cmd ListClientsCmd) (*ListClientsResult, error) {
	// Convert PoolID to InternalPoolID if provided
	var internalPoolID *pool.PoolInternalID
	if cmd.PoolID != nil {
		p, err := s.poolRepo.FindByPoolID(ctx, *cmd.PoolID)
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
		}
		if p == nil {
			return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
		}
		internalPoolID = p.InternalID() // already returns a pointer
	}

	clients, err := s.clientRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       internalPoolID,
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
