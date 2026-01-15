package client

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

func (c *Client) UpdateName(name ClientName) {
	c.name = name
	c.updatedAt = time.Now()
}

func (c *Client) UpdatePoolID(poolID pool.PoolID) {
	c.poolID = poolID
	c.updatedAt = time.Now()
}
