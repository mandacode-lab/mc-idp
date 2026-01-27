package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ClientRepositoryListFilter struct {
	PoolID       *pool.PoolID
	NameContains *string
}

type FullClient struct {
	Client *client.Client
	Pool   *pool.Pool
}

type ClientRepository interface {
	Create(ctx context.Context, c *client.Client) (*client.Client, error)
	CreateTx(ctx context.Context, tx Tx, c *client.Client) (*client.Client, error)
	Update(ctx context.Context, c *client.Client) error
	UpdateTx(ctx context.Context, tx Tx, c *client.Client) error
	Delete(ctx context.Context, clientID client.ClientID) error
	DeleteTx(ctx context.Context, tx Tx, clientID client.ClientID) error
	List(ctx context.Context, opts ListOptions, filter *ClientRepositoryListFilter) ([]*client.Client, error)
	FindByID(ctx context.Context, id client.ClientInternalID) (*client.Client, error)
	FindByClientID(ctx context.Context, clientID client.ClientID) (*client.Client, error)
	FindFullByClientID(ctx context.Context, clientID client.ClientID) (*FullClient, error)
}
