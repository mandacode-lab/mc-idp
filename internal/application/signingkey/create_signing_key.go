package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateSigningKeyCmd struct {
	PoolID    pool.PoolID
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
}

func NewCreateSigningKeyService(signingKeyRepo repo.SigningKeyRepository) CreateSigningKeyService {
	return &createSigningKeyService{
		signingKeyRepo: signingKeyRepo,
	}
}

var _ CreateSigningKeyService = (*createSigningKeyService)(nil)

func (s *createSigningKeyService) Execute(ctx context.Context, cmd CreateSigningKeyCmd) (*CreateSigningKeyResult, error) {
	// TODO: Implement signing key creation logic
	return &CreateSigningKeyResult{}, nil
}
