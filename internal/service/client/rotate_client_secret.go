package client

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// RotateClientSecret implements [service.ClientService].
func (s *Service) RotateClientSecret(ctx context.Context, input service.RotateClientSecretCmd) (*service.RotateClientSecretResult, error) {
	c, err := s.clientRepo.FindByClientID(ctx, input.ClientID)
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
		return nil, merr.New(merr.ErrInternalServerError, "failed to rotate secret", err)
	}

	return &service.RotateClientSecretResult{
		RawSecret: secretBytes,
	}, nil
}
