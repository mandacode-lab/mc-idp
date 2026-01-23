package client

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new client.
func (r *Repository) Create(ctx context.Context, c *client.Client) error {
	_, err := r.client.AppClient.Create().
		SetID(c.ID().String()).
		SetClientID(c.ClientID().String()).
		SetEncryptedSecret(c.Secret().String()).
		SetName(c.Name().String()).
		SetAudiences(audiencesToStrings(c.Audiences())).
		SetPoolID(c.PoolID().String()).
		Save(ctx)

	return err
}

// CreateWithTx creates a new client within a transaction.
func (r *Repository) CreateWithTx(ctx context.Context, tx repo.Tx, c *client.Client) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, c)
	}

	_, err := entTx.AppClient.Create().
		SetID(c.ID().String()).
		SetClientID(c.ClientID().String()).
		SetEncryptedSecret(c.Secret().String()).
		SetName(c.Name().String()).
		SetAudiences(audiencesToStrings(c.Audiences())).
		SetPoolID(c.PoolID().String()).
		Save(ctx)

	return err
}
