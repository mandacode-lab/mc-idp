package signingkey

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/crypto"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateSigningKeyCmd struct {
	Algorithm signingkey.KeyAlgorithm
}

type CreateSigningKeyResult struct {
	KeyID signingkey.KeyID
}

type CreateSigningKeyService interface {
	Execute(ctx context.Context, cmd CreateSigningKeyCmd) (*CreateSigningKeyResult, error)
}

type createSigningKeyService struct {
	signingKeyRepo repo.SigningKeyRepository
	keyGen         crypto.KeyGenerator
	encryptor      encrypt.Encryptor
	rand           rand.Generator
}

func NewCreateSigningKeyService(
	signingKeyRepo repo.SigningKeyRepository,
	keyGen crypto.KeyGenerator,
	encryptor encrypt.Encryptor,
	rand rand.Generator,
) CreateSigningKeyService {
	return &createSigningKeyService{
		signingKeyRepo: signingKeyRepo,
		keyGen:         keyGen,
		encryptor:      encryptor,
		rand:           rand,
	}
}

var _ CreateSigningKeyService = (*createSigningKeyService)(nil)

func (s *createSigningKeyService) Execute(ctx context.Context, cmd CreateSigningKeyCmd) (*CreateSigningKeyResult, error) {
	// Validate algorithm
	if err := cmd.Algorithm.Validate(); err != nil {
		return nil, merr.New(merr.ErrBadRequest, "invalid algorithm", err)
	}

	// Generate internal ID
	internalIDStr, err := s.rand.GenerateULID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate internal ID", err)
	}
	internalID, err := signingkey.NewSigningKeyInternalID(internalIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create signing key internal ID", err)
	}

	// Generate key pair (includes key ID, private key, and public key)
	keyPair, err := s.keyGen.GenerateKeyPair(cmd.Algorithm)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate key pair", err)
	}

	// Encrypt the private key
	securePrivateKey := domain.NewSecureBytes(keyPair.PrivateKey)
	encryptedSecret, err := s.encryptor.Encrypt(securePrivateKey)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to encrypt private key", err)
	}

	encSecret, err := signingkey.NewEncryptedSecret(encryptedSecret)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create encrypted secret", err)
	}

	// Prepare public key (nil for symmetric algorithms)
	var publicKey *signingkey.PublicKey
	if len(keyPair.PublicKey) > 0 {
		pk, err := signingkey.NewPublicKey(keyPair.PublicKey)
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to create public key", err)
		}
		publicKey = &pk
	}

	// Create signing key entity
	newSigningKey := signingkey.NewSigningKey(
		internalID,
		keyPair.KeyID,
		cmd.Algorithm,
		encSecret,
		publicKey,
		time.Now(),
	)

	// Save to repository
	if err := s.signingKeyRepo.Create(ctx, newSigningKey); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create signing key", err)
	}

	return &CreateSigningKeyResult{
		KeyID: keyPair.KeyID,
	}, nil
}
