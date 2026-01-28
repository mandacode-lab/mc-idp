package tokenpolicy

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	entkey "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.TokenPolicyRepository].
func (r *TokenPolicyRepository) Update(ctx context.Context, tp *tokenpolicy.TokenPolicy) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, tp); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.TokenPolicyRepository].
func (r *TokenPolicyRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, tp *tokenpolicy.TokenPolicy) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, tp)
	}

	return r.update(ctx, entTx, tp)
}

// update handles the actual update logic within a transaction
func (r *TokenPolicyRepository) update(ctx context.Context, tx *ent.Tx, tp *tokenpolicy.TokenPolicy) error {
	if tp.ID() == nil {
		return &tokenPolicyError{message: "token policy ID is required for update"}
	}

	builder := tx.TokenPolicy.UpdateOneID(tp.ID().Int64()).
		SetName(tp.Name().String()).
		SetAudiences(audienceToStringList(tp.Audiences())).
		SetDuration(int64(tp.Duration())).
		SetUpdatedAt(time.Now())

	// Update current signing key
	if tp.CurrentKeyID() != "" {
		key, err := tx.SigningKey.Query().
			Where(entkey.KeyIDEQ(tp.CurrentKeyID().String())).
			Only(ctx)
		if err != nil {
			return err
		}
		builder.SetCurrentKeyID(key.ID)
	} else {
		builder.ClearCurrentKeyID()
	}

	_, err := builder.Save(ctx)
	return err
}

// tokenPolicyError is a simple error type for token policy repository errors
type tokenPolicyError struct {
	message string
}

func (e *tokenPolicyError) Error() string {
	return e.message
}
