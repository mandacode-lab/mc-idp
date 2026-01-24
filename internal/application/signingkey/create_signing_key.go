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
	internalID := signingkey.SigningKeyInternalID(internalIDStr)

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

	// Prepare public key (nil for symmetric algorithms)
	var publicKey *signingkey.PublicKey
	if len(keyPair.PublicKey) > 0 {
		pk := signingkey.PublicKey(keyPair.PublicKey)
		publicKey = &pk
	}

	// Create signing key entity
	now := time.Now()
	newSigningKey := signingkey.NewSigningKey(
		internalID,
		keyPair.KeyID,
		cmd.Algorithm,
		signingkey.KeyStatusActive,
		signingkey.EncryptedSecret(encryptedSecret),
		publicKey,
		nil, // rotatedAt
		nil, // expiresAt
		now,
		now,
	)

	// Save to repository
	if err := s.signingKeyRepo.Create(ctx, newSigningKey); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create signing key", err)
	}

	return &CreateSigningKeyResult{
		KeyID: keyPair.KeyID,
	}, nil
}
