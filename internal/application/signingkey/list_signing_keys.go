package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListSigningKeysCmd struct {
	PoolID *pool.PoolID
	Active *bool
	KeyID  *signingkey.KeyID
	Limit  int
	Offset int
}

type ListSigningKeysResult struct {
	Keys []SigningKeyView
}

type ListSigningKeysService interface {
	Execute(ctx context.Context, cmd ListSigningKeysCmd) (*ListSigningKeysResult, error)
}

type listSigningKeysService struct {
	signingKeyRepo repo.SigningKeyRepository
}

func NewListSigningKeysService(signingKeyRepo repo.SigningKeyRepository) ListSigningKeysService {
	return &listSigningKeysService{
		signingKeyRepo: signingKeyRepo,
	}
}

var _ ListSigningKeysService = (*listSigningKeysService)(nil)

func (s *listSigningKeysService) Execute(ctx context.Context, cmd ListSigningKeysCmd) (*ListSigningKeysResult, error) {
	// TODO: Implement proper list logic with pagination
	// For now, use FindByPoolID if PoolID is provided
	var keys []*signingkey.SigningKey
	var err error

	if cmd.PoolID != nil {
		keys, err = s.signingKeyRepo.FindByPoolID(ctx, *cmd.PoolID, repo.ListOptions{
			Limit:  cmd.Limit,
			Offset: cmd.Offset,
		}, &repo.SigningKeyRepositoryListFilter{
			Active: cmd.Active,
			KeyID:  cmd.KeyID,
		})
	} else {
		// No pool filter - return empty for now
		keys = []*signingkey.SigningKey{}
		err = nil
	}

	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list signing keys", err)
	}

	return &ListSigningKeysResult{
		Keys: NewSigningKeySliceFromDomain(keys),
	}, nil
}
