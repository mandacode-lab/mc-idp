package client

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateClientCmd struct {
	PoolID    pool.PoolID
	Name      client.ClientName
	Audiences []domain.Audience
}

type CreateClientResult struct {
	Client    ClientView
	RawSecret []byte
}

type CreateClientService interface {
	Execute(ctx context.Context, cmd CreateClientCmd) (*CreateClientResult, error)
}

type createClientService struct {
	clientRepo repo.ClientRepository
	poolRepo   repo.PoolRepository
	encryptor  encrypt.Encryptor
	rand       rand.Generator
}

func NewCreateClientService(
	clientRepo repo.ClientRepository,
	poolRepo repo.PoolRepository,
	encryptor encrypt.Encryptor,
	rand rand.Generator,
) CreateClientService {
	return &createClientService{
		clientRepo: clientRepo,
		poolRepo:   poolRepo,
		encryptor:  encryptor,
		rand:       rand,
	}
}

var _ CreateClientService = (*createClientService)(nil)

func (s *createClientService) Execute(ctx context.Context, cmd CreateClientCmd) (*CreateClientResult, error) {
	// Find pool by public ID to get internal ID
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	// Generate ClientID
	clientIDStr, err := s.rand.GenerateRandomString(32)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate client ID", err)
	}
	clientID, err := client.NewClientID(clientIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create client ID", err)
	}

	// Generate Secret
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

	encSecret, err := client.NewEncryptedSecret(encryptedSecret)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create encrypted secret", err)
	}

	// Create client
	now := time.Now()
	newClient := client.NewClient(
		nil,
		clientID,
		encSecret,
		cmd.Name,
		cmd.Audiences,
		*poolEntity.ID(), // dereference pointer
		now,
		now,
	)

	createdClient, err := s.clientRepo.Create(ctx, newClient)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create client", err)
	}

	// Prepare result
	return &CreateClientResult{
		Client:    NewClientFromDomain(createdClient, poolEntity),
		RawSecret: secretBytes,
	}, nil
}
