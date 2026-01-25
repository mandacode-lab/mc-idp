package client

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ClientInternalID string

func (i ClientInternalID) String() string {
	return string(i)
}

type ClientID string

func (c ClientID) String() string {
	return string(c)
}

type ClientName string

func (c ClientName) String() string {
	return string(c)
}

type EncryptedSecret string

func (e EncryptedSecret) String() string {
	return string(e)
}

type Client struct {
	id        ClientInternalID
	clientID  ClientID
	secret    EncryptedSecret
	name      ClientName
	audiences []domain.Audience
	createdAt time.Time
	updatedAt time.Time
	// Edges
	poolID pool.PoolInternalID
}

func NewClient(
	id ClientInternalID,
	clientID ClientID,
	secret EncryptedSecret,
	name ClientName,
	audiences []domain.Audience,
	poolID pool.PoolInternalID,
	createdAt time.Time,
	updatedAt time.Time,
) *Client {
	return &Client{
		id:        id,
		clientID:  clientID,
		secret:    secret,
		name:      name,
		audiences: audiences,
		poolID:    poolID,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (c *Client) ID() ClientInternalID         { return c.id }
func (c *Client) ClientID() ClientID           { return c.clientID }
func (c *Client) Secret() EncryptedSecret      { return c.secret }
func (c *Client) Name() ClientName             { return c.name }
func (c *Client) Audiences() []domain.Audience { return c.audiences }
func (c *Client) CreatedAt() time.Time         { return c.createdAt }
func (c *Client) UpdatedAt() time.Time         { return c.updatedAt }
func (c *Client) PoolID() pool.PoolInternalID  { return c.poolID }
