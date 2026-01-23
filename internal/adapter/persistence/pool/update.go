package pool

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing pool.
func (r *Repository) Update(ctx context.Context, p *pool.Pool) error {
	_, err := r.client.Pool.UpdateOneID(p.ID().String()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetAudiences(audiencesToStrings(p.Audiences())).
		SetIssuer(p.Issuer().String()).
		Save(ctx)

	return err
}

// UpdateWithTx updates an existing pool within a transaction.
func (r *Repository) UpdateWithTx(ctx context.Context, tx repo.Tx, p *pool.Pool) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, p)
	}

	_, err := entTx.Pool.UpdateOneID(p.ID().String()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetAudiences(audiencesToStrings(p.Audiences())).
		SetIssuer(p.Issuer().String()).
		Save(ctx)

	return err
}
