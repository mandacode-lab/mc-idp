package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type ClientRepository interface {
	Create(ctx context.Context, c *client.Client) error
	CreateWithTx(ctx context.Context, tx Tx, c *client.Client) error
	FindByClientID(ctx context.Context, clientID client.ClientID) (*client.Client, error)
	Update(ctx context.Context, c *client.Client) error
	UpdateWithTx(ctx context.Context, tx Tx, c *client.Client) error
	Delete(ctx context.Context, clientID client.ClientID) error
	DeleteWithTx(ctx context.Context, tx Tx, clientID client.ClientID) error
}
