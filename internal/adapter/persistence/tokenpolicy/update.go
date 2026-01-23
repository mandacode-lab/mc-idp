package tokenpolicy

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	domainpolicy "github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing token policy.
func (r *Repository) Update(ctx context.Context, tp *domainpolicy.TokenPolicy) error {
	update := r.client.TokenPolicy.UpdateOneID(tp.InternalID().String()).
		SetName(tp.Name().String()).
		SetTokenType(tp.TokenType()).
		SetAudiences(audiencesToStrings(tp.Audiences())).
		SetDuration(int64(tp.Duration()))

	if tp.CurrentKeyID() != "" {
		update = update.SetCurrentKeyID(tp.CurrentKeyID().String())
	} else {
		update = update.ClearCurrentKeyID()
	}

	_, err := update.Save(ctx)
	return err
}

// UpdateTx updates an existing token policy within a transaction.
func (r *Repository) UpdateTx(ctx context.Context, tx repo.Tx, tp *domainpolicy.TokenPolicy) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, tp)
	}

	update := entTx.TokenPolicy.UpdateOneID(tp.InternalID().String()).
		SetName(tp.Name().String()).
		SetTokenType(tp.TokenType()).
		SetAudiences(audiencesToStrings(tp.Audiences())).
		SetDuration(int64(tp.Duration()))

	if tp.CurrentKeyID() != "" {
		update = update.SetCurrentKeyID(tp.CurrentKeyID().String())
	} else {
		update = update.ClearCurrentKeyID()
	}

	_, err := update.Save(ctx)
	return err
}
