package client

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type Client struct {
	id        InternalID
	clientID  ClientID
	secret    EncryptedSecret
	name      ClientName
	createdAt time.Time
	updatedAt time.Time
	// Edges
	poolID pool.PoolID
}

func NewClient(
	id InternalID,
	clientID ClientID,
	secret EncryptedSecret,
	name ClientName,
	createdAt time.Time,
	updatedAt time.Time,
) *Client {
	return &Client{
		id:        id,
		clientID:  clientID,
		secret:    secret,
		name:      name,
		createdAt: createdAt,
	}
}

func (c *Client) ID() InternalID          { return c.id }
func (c *Client) ClientID() ClientID      { return c.clientID }
func (c *Client) Secret() EncryptedSecret { return c.secret }
func (c *Client) Name() ClientName        { return c.name }
func (c *Client) CreatedAt() time.Time    { return c.createdAt }
func (c *Client) UpdatedAt() time.Time    { return c.updatedAt }
func (c *Client) PoolID() pool.PoolID     { return c.poolID }
