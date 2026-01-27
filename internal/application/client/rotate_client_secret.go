package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RotateClientSecretCmd struct {
	ClientID client.ClientID
}

type RotateClientSecretResult struct {
	RawSecret []byte
}

type RotateClientSecretService interface {
	Execute(ctx context.Context, cmd RotateClientSecretCmd) (*RotateClientSecretResult, error)
}

type rotateClientSecretService struct {
	clientRepo repo.ClientRepository
	encryptor  encrypt.Encryptor
	rand       rand.Generator
}

func NewRotateClientSecretService(
	clientRepo repo.ClientRepository,
	encryptor encrypt.Encryptor,
	rand rand.Generator,
) RotateClientSecretService {
	return &rotateClientSecretService{
		clientRepo: clientRepo,
		encryptor:  encryptor,
		rand:       rand,
	}
}

var _ RotateClientSecretService = (*rotateClientSecretService)(nil)

func (s *rotateClientSecretService) Execute(ctx context.Context, cmd RotateClientSecretCmd) (*RotateClientSecretResult, error) {
	c, err := s.clientRepo.FindByClientID(ctx, cmd.ClientID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}

	if c == nil {
		return nil, merr.New(merr.ErrNotFound, "client not found", nil)
	}

	// Generate new Secret
	secretStr, err := s.rand.GenerateRandomString(64)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate secret", err)
	}
	secretBytes := []byte(secretStr)

	// Encrypt secret
	secureSecret := domain.NewSecureBytes(secretBytes)
	encryptedSecret, err := s.encryptor.Encrypt(secureSecret)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to encrypt secret", err)
	}

	// Update client secret
	c.UpdateSecret(client.EncryptedSecret(encryptedSecret))

	if err := s.clientRepo.Update(ctx, c); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update client", err)
	}

	return &RotateClientSecretResult{
		RawSecret: secretBytes,
	}, nil
}
