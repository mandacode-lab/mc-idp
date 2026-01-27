package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type VerifyClientCmd struct {
	ClientID string
	Secret   string
}

type VerifyClientResult struct {
	Valid bool
}

type VerifyClientService interface {
	Execute(ctx context.Context, cmd VerifyClientCmd) (*VerifyClientResult, error)
}

type verifyClientService struct {
	clientRepo repo.ClientRepository
	encryptor  encrypt.Encryptor
}

func NewVerifyClientService(
	clientRepo repo.ClientRepository,
	encryptor encrypt.Encryptor,
) VerifyClientService {
	return &verifyClientService{
		clientRepo: clientRepo,
		encryptor:  encryptor,
	}
}

var _ VerifyClientService = (*verifyClientService)(nil)

func (s *verifyClientService) Execute(ctx context.Context, cmd VerifyClientCmd) (*VerifyClientResult, error) {
	clientID, err := client.NewClientID(cmd.ClientID)
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "invalid client ID", err)
	}

	// Find client by ClientID
	c, err := s.clientRepo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return &VerifyClientResult{
			Valid: false,
		}, nil
	}

	// Decrypt stored secret
	decryptedSecret, err := s.encryptor.Decrypt([]byte(c.Secret()))
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt secret", err)
	}

	// Compare with input secret bytes (this will consume decryptedSecret)
	valid, err := decryptedSecret.Compare([]byte(cmd.Secret))
	if err != nil {
		return &VerifyClientResult{
			Valid: false,
		}, nil
	}

	return &VerifyClientResult{
		Valid: valid,
	}, nil
}
