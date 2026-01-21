package client

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetClientCmd struct {
	ClientID client.ClientID
}

type GetClientResult struct {
	Client ClientView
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
		Client: NewClientFromDomain(c),
	}, nil
}
