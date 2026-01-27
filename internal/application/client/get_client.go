package client

import (
	"context"

	"github.com/go-mandacode/merr"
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
	fullClient, err := s.clientRepo.FindFullByClientID(ctx, cmd.ClientID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if fullClient == nil {
		return nil, merr.New(merr.ErrNotFound, "client not found", nil)
	}

	return &GetClientResult{
		Client: NewClientFromDomain(fullClient.Client, fullClient.Pool),
	}, nil
}
