package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteSigningKeyCmd struct {
	KeyID signingkey.KeyID
}

type DeleteSigningKeyService interface {
	Execute(ctx context.Context, cmd DeleteSigningKeyCmd) error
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

func (s *deleteSigningKeyService) Execute(ctx context.Context, cmd DeleteSigningKeyCmd) error {
	if err := s.signingKeyRepo.Delete(ctx, cmd.KeyID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete signing key", err)
	}

	return nil
}
