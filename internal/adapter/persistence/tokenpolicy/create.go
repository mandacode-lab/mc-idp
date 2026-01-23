package tokenpolicy

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	domainpolicy "github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new token policy.
func (r *Repository) Create(ctx context.Context, tp *domainpolicy.TokenPolicy) error {
	_, err := r.client.TokenPolicy.Create().
		SetID(tp.InternalID().String()).
		SetPoolID(tp.PoolID().String()).
		SetName(tp.Name().String()).
		SetTokenType(tp.TokenType()).
		SetAudiences(audiencesToStrings(tp.Audiences())).
		SetDuration(int64(tp.Duration())).
		Save(ctx)

	return err
}

// CreateTx creates a new token policy within a transaction.
func (r *Repository) CreateTx(ctx context.Context, tx repo.Tx, tp *domainpolicy.TokenPolicy) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, tp)
	}

	_, err := entTx.TokenPolicy.Create().
		SetID(tp.InternalID().String()).
		SetPoolID(tp.PoolID().String()).
		SetName(tp.Name().String()).
		SetTokenType(tp.TokenType()).
		SetAudiences(audiencesToStrings(tp.Audiences())).
		SetDuration(int64(tp.Duration())).
		Save(ctx)

	return err
}
