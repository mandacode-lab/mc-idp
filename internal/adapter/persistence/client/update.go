package client

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.ClientRepository].
func (r *ClientRepository) Update(ctx context.Context, c *client.Client) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, c); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.ClientRepository].
func (r *ClientRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, c *client.Client) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, c)
	}

	return r.update(ctx, entTx, c)
}

// update handles the actual update logic within a transaction
func (r *ClientRepository) update(ctx context.Context, tx *ent.Tx, c *client.Client) error {
	if c.ID() == nil {
		return &clientError{message: "client ID is required for update"}
	}

	audiences := audienceToStringList(c.Audiences())

	_, err := tx.AppClient.UpdateOneID(c.ID().Int64()).
		SetEncryptedSecret(c.Secret().Bytes()).
		SetName(c.Name().String()).
		SetAudiences(audiences).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	return err
}

// clientError is a simple error type for client repository errors
type clientError struct {
	message string
}

func (e *clientError) Error() string {
	return e.message
}
