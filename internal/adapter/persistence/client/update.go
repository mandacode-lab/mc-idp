package client

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing client.
func (r *Repository) Update(ctx context.Context, c *client.Client) error {
	_, err := r.client.AppClient.UpdateOneID(c.ID().String()).
		SetClientID(c.ClientID().String()).
		SetEncryptedSecret(c.Secret().String()).
		SetName(c.Name().String()).
		SetAudiences(audiencesToStrings(c.Audiences())).
		SetPoolID(c.PoolID().String()).
		Save(ctx)

	return err
}

// UpdateWithTx updates an existing client within a transaction.
func (r *Repository) UpdateWithTx(ctx context.Context, tx repo.Tx, c *client.Client) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, c)
	}

	_, err := entTx.AppClient.UpdateOneID(c.ID().String()).
		SetClientID(c.ClientID().String()).
		SetEncryptedSecret(c.Secret().String()).
		SetName(c.Name().String()).
		SetAudiences(audiencesToStrings(c.Audiences())).
		SetPoolID(c.PoolID().String()).
		Save(ctx)

	return err
}
