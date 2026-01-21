package client

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ClientView struct {
	PoolID    pool.PoolID
	Name      client.ClientName
	ClientID  client.ClientID
	Audiences []domain.Audience
	CreatedAt time.Time
	UpdatedAt time.Time
}

type GetClientCmd struct {
	ClientID client.ClientID
}

type GetClientResult struct {
	ClientView
}

type GetClientService interface {
	Execute(ctx context.Context, cmd GetClientCmd) (*GetClientResult, error)
}

type getClientService struct {
	clientRepo repo.ClientRepository
}

func NewGetClientService(clientRepo repo.ClientRepository) GetClientService {
	return &getClientService{
		clientRepo: clientRepo,
	}
}

var _ GetClientService = (*getClientService)(nil)

func (s *getClientService) Execute(ctx context.Context, cmd GetClientCmd) (*GetClientResult, error) {
	c, err := s.clientRepo.FindByClientID(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}

	if c == nil {
		return nil, err
	}

	return &GetClientResult{
		ClientView: ClientView{
			PoolID:    c.PoolID(),
			Name:      c.Name(),
			ClientID:  c.ClientID(),
			Audiences: c.Audiences(),
			CreatedAt: c.CreatedAt(),
			UpdatedAt: c.UpdatedAt(),
		},
	}, nil
}
