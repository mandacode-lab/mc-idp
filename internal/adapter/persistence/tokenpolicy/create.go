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

// Create implements [repo.TokenPolicyRepository].
func (r *TokenPolicyRepository) Create(ctx context.Context, tp *tokenpolicy.TokenPolicy) (*tokenpolicy.TokenPolicy, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, tp)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// CreateTx implements [repo.TokenPolicyRepository].
func (r *TokenPolicyRepository) CreateTx(ctx context.Context, repoTx repo.Tx, tp *tokenpolicy.TokenPolicy) (*tokenpolicy.TokenPolicy, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, tp)
	}

	created, err := r.create(ctx, entTx, tp)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// create handles the actual creation logic within a transaction
func (r *TokenPolicyRepository) create(ctx context.Context, tx *ent.Tx, tp *tokenpolicy.TokenPolicy) (*ent.TokenPolicy, error) {
	now := time.Now()

	// Get current signing key ID if set
	var currentKeyID *int64
	if tp.CurrentKeyID() != "" {
		key, err := tx.SigningKey.Query().
			Where(entkey.KeyIDEQ(tp.CurrentKeyID().String())).
			Only(ctx)
		if err != nil {
			return nil, err
		}
		currentKeyID = &key.ID
	}

	builder := tx.TokenPolicy.Create().
		SetPolicyID(tp.PolicyID().String()).
		SetPoolID(tp.PoolID().Int64()).
		SetName(tp.Name().String()).
		SetTokenType(tp.TokenType()).
		SetAudiences(audienceToStringList(tp.Audiences())).
		SetDuration(int64(tp.Duration())).
		SetCreatedAt(now).
		SetUpdatedAt(now)

	if currentKeyID != nil {
		builder.SetCurrentKeyID(*currentKeyID)
	}

	return builder.Save(ctx)
}
