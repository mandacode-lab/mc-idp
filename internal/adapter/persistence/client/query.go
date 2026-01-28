package client

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByID implements [repo.ClientRepository].
func (r *ClientRepository) FindByID(ctx context.Context, id client.ClientInternalID) (*client.Client, error) {
	c, err := r.client.AppClient.Query().
		Where(entclient.IDEQ(id.Int64())).
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(c), nil
}

// FindByClientID implements [repo.ClientRepository].
func (r *ClientRepository) FindByClientID(ctx context.Context, clientID client.ClientID) (*client.Client, error) {
	c, err := r.client.AppClient.Query().
		Where(entclient.ClientIDEQ(clientID.String())).
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(c), nil
}

// FindFullByClientID implements [repo.ClientRepository].
func (r *ClientRepository) FindFullByClientID(ctx context.Context, clientID client.ClientID) (*repo.FullClient, error) {
	c, err := r.client.AppClient.Query().
		Where(entclient.ClientIDEQ(clientID.String())).
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toFullDomain(c), nil
}

// List implements [repo.ClientRepository].
func (r *ClientRepository) List(ctx context.Context, opts repo.ListOptions, filter *repo.ClientRepositoryListFilter) ([]*client.Client, error) {
	query := r.client.AppClient.Query().
		WithPool()

	// Apply filters
	if filter != nil {
		if filter.PoolID != nil {
			query = query.Where(entclient.HasPoolWith(entpool.PoolIDEQ(filter.PoolID.String())))
		}
		if filter.NameContains != nil {
			query = query.Where(entclient.NameContains(*filter.NameContains))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by
	query = query.Order(ent.Asc(entclient.FieldCreatedAt))

	clients, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(clients), nil
}
