package client

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// toDomain converts an ent.AppClient to a domain client.Client
// Note: Requires Pool edge to be loaded
func toDomain(c *ent.AppClient) *client.Client {
	if c == nil {
		return nil
	}

	var poolID pool.PoolInternalID
	if c.Edges.Pool != nil {
		poolID = pool.PoolInternalID(c.Edges.Pool.ID)
	}

	audiences := make([]domain.Audience, len(c.Audiences))
	for i, a := range c.Audiences {
		audiences[i] = domain.Audience(a)
	}

	return client.NewClient(
		newClientInternalID(c.ID),
		client.ClientID(c.ClientID),
		client.EncryptedSecret(c.EncryptedSecret),
		client.ClientName(c.Name),
		audiences,
		poolID,
		c.CreatedAt,
		c.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.AppClient to a slice of domain client.Client
func toDomainList(clients []*ent.AppClient) []*client.Client {
	result := make([]*client.Client, len(clients))
	for i, c := range clients {
		result[i] = toDomain(c)
	}
	return result
}

// toFullDomain converts an ent.AppClient with edges to a FullClient
func toFullDomain(c *ent.AppClient) *repo.FullClient {
	if c == nil {
		return nil
	}

	return &repo.FullClient{
		Client: toDomain(c),
		Pool:   poolToDomain(c.Edges.Pool),
	}
}

// poolToDomain converts an ent.Pool to a domain pool.Pool
func poolToDomain(p *ent.Pool) *pool.Pool {
	if p == nil {
		return nil
	}

	return pool.NewPool(
		newPoolInternalIDPtr(p.ID),
		pool.PoolID(p.PoolID),
		pool.PoolName(p.Name),
		pool.PoolDescription(p.Description),
		pool.Issuer(p.Issuer),
		p.CreatedAt,
		p.UpdatedAt,
	)
}

func newClientInternalID(id int64) *client.ClientInternalID {
	cid := client.ClientInternalID(id)
	return &cid
}

func newPoolInternalIDPtr(id int64) *pool.PoolInternalID {
	pid := pool.PoolInternalID(id)
	return &pid
}
