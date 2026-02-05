package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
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

func (s *deleteSigningKeyService) Execute(ctx context.Context, cmd DeleteSigningKeyCmd) error {
	key, err := s.signingKeyRepo.FindByKeyID(ctx, cmd.KeyID)
	if err != nil {
		return merr.New(merr.ErrInternal, "failed to find signing key", err)
	}

	if key == nil {
		return merr.New(merr.ErrNotFound, "signing key not found", nil)
	}

	if err := s.signingKeyRepo.Delete(ctx, cmd.KeyID); err != nil {
		return merr.New(merr.ErrInternal, "failed to delete signing key", err)
	}

	return nil
}
