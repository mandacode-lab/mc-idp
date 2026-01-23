package client

import (
	"context"

	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a client by client ID.
func (r *Repository) Delete(ctx context.Context, clientID client.ClientID) error {
	_, err := r.client.AppClient.Delete().
		Where(entclient.ClientID(clientID.String())).
		Exec(ctx)
	return err
}

// DeleteWithTx deletes a client by client ID within a transaction.
func (r *Repository) DeleteWithTx(ctx context.Context, tx repo.Tx, clientID client.ClientID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, clientID)
	}

	_, err := entTx.AppClient.Delete().
		Where(entclient.ClientID(clientID.String())).
		Exec(ctx)
	return err
}
