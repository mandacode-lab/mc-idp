package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteSigningKeyCmd struct {
	KeyID signingkey.KeyID
}

type DeleteSigningKeyResult struct {
	Success bool
}

type DeleteSigningKeyService interface {
	Execute(ctx context.Context, cmd DeleteSigningKeyCmd) (*DeleteSigningKeyResult, error)
}

type deleteSigningKeyService struct {
	signingKeyRepo repo.SigningKeyRepository
}

func NewDeleteSigningKeyService(signingKeyRepo repo.SigningKeyRepository) DeleteSigningKeyService {
	return &deleteSigningKeyService{
		signingKeyRepo: signingKeyRepo,
	}
}

var _ DeleteSigningKeyService = (*deleteSigningKeyService)(nil)

func (s *deleteSigningKeyService) Execute(ctx context.Context, cmd DeleteSigningKeyCmd) (*DeleteSigningKeyResult, error) {
	if err := s.signingKeyRepo.Delete(ctx, cmd.KeyID); err != nil {
		return nil, err
	}

	return &DeleteSigningKeyResult{
		Success: true,
	}, nil
}
