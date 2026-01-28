package client

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	entappclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.ClientRepository].
func (r *ClientRepository) Create(ctx context.Context, c *client.Client) (*client.Client, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, c)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Reload with Pool edge
	created, err = r.client.AppClient.Query().
		Where(entappclient.IDEQ(created.ID)).
		WithPool().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// CreateTx implements [repo.ClientRepository].
func (r *ClientRepository) CreateTx(ctx context.Context, repoTx repo.Tx, c *client.Client) (*client.Client, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, c)
	}

	created, err := r.create(ctx, entTx, c)
	if err != nil {
		return nil, err
	}

	// Reload with Pool edge
	created, err = entTx.AppClient.Query().
		Where(entappclient.IDEQ(created.ID)).
		WithPool().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// create handles the actual creation logic within a transaction
func (r *ClientRepository) create(ctx context.Context, tx *ent.Tx, c *client.Client) (*ent.AppClient, error) {
	now := time.Now()
	audiences := audienceToStringList(c.Audiences())

	created, err := tx.AppClient.Create().
		SetClientID(c.ClientID().String()).
		SetEncryptedSecret(c.Secret().Bytes()).
		SetName(c.Name().String()).
		SetAudiences(audiences).
		SetPoolID(c.PoolID().Int64()).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func audienceToStringList(audiences []domain.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = a.String()
	}
	return result
}
