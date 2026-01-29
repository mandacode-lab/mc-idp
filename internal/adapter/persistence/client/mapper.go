package client

import (
	"github.com/mandacode-com/mandacode-idp/ent"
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

	poolID := pool.PoolInternalID(c.PoolID)

	audiences := make([]client.Audience, len(c.Audiences))
	for i, a := range c.Audiences {
		aud, err := client.NewAudience(a)
		if err != nil {
			// For now, we'll just skip invalid audiences
			// In a production environment, you might want to log this
			continue
		}
		audiences[i] = aud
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

func newClientInternalID(id int) *client.ClientInternalID {
	cid := client.ClientInternalID(id)
	return &cid
}

func newPoolInternalIDPtr(id int) *pool.PoolInternalID {
	pid := pool.PoolInternalID(id)
	return &pid
}
