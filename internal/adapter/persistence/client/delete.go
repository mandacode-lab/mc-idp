package client

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.ClientRepository].
func (r *clientRepository) Delete(ctx context.Context, clientID client.ClientID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, clientID); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.ClientRepository].
func (r *clientRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, clientID client.ClientID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, clientID)
	}

	return r.delete(ctx, entTx, clientID)
}

// delete handles the actual deletion logic within a transaction
func (r *clientRepository) delete(ctx context.Context, tx *ent.Tx, clientID client.ClientID) error {
	// Find the client to get the ID
	c, err := tx.AppClient.Query().
		Where(entclient.ClientIDEQ(clientID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.AppClient.DeleteOneID(c.ID).Exec(ctx)
}
