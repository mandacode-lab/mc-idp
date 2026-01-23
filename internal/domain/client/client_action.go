package client

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

func (c *Client) UpdateName(name ClientName) {
	c.name = name
	c.updatedAt = time.Now()
}

func (c *Client) UpdatePoolID(poolID pool.PoolInternalID) {
	c.poolID = poolID
	c.updatedAt = time.Now()
}

func (c *Client) UpdateSecret(secret EncryptedSecret) {
	c.secret = secret
	c.updatedAt = time.Now()
}

func (c *Client) UpdateAudiences(audiences []domain.Audience) {
	c.audiences = audiences
	c.updatedAt = time.Now()
}
