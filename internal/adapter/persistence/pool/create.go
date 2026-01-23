package pool

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new pool.
func (r *Repository) Create(ctx context.Context, p *pool.Pool) error {
	_, err := r.client.Pool.Create().
		SetID(p.ID().String()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetAudiences(audiencesToStrings(p.Audiences())).
		SetIssuer(p.Issuer().String()).
		Save(ctx)

	return err
}

// CreateWithTx creates a new pool within a transaction.
func (r *Repository) CreateWithTx(ctx context.Context, tx repo.Tx, p *pool.Pool) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, p)
	}

	_, err := entTx.Pool.Create().
		SetID(p.ID().String()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetAudiences(audiencesToStrings(p.Audiences())).
		SetIssuer(p.Issuer().String()).
		Save(ctx)

	return err
}
