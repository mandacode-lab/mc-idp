package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RotateSigningKeyCmd struct {
	PoolID    pool.PoolID
	Algorithm signingkey.KeyAlgorithm
}

type RotateSigningKeyResult struct {
	OldKeyID signingkey.KeyID
	NewKeyID signingkey.KeyID
}

type RotateSigningKeyService interface {
	Execute(ctx context.Context, cmd RotateSigningKeyCmd) (*RotateSigningKeyResult, error)
}

type rotateSigningKeyService struct {
	signingKeyRepo repo.SigningKeyRepository
}

func NewRotateSigningKeyService(signingKeyRepo repo.SigningKeyRepository) RotateSigningKeyService {
	return &rotateSigningKeyService{
		signingKeyRepo: signingKeyRepo,
	}
}

var _ RotateSigningKeyService = (*rotateSigningKeyService)(nil)

func (s *rotateSigningKeyService) Execute(ctx context.Context, cmd RotateSigningKeyCmd) (*RotateSigningKeyResult, error) {
	// TODO: Implement signing key rotation logic
	return &RotateSigningKeyResult{}, nil
}
