package client

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	repo "github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// toDomain converts an ent.AppClient to a domain client.Client
// Note: Requires Pool edge to be loaded
func toDomain(c *ent.AppClient) (*client.Client, error) {
	if c == nil {
		return nil, fmt.Errorf("client entity is nil")
	}

	poolID, err := pool.NewPoolInternalID(c.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	audiences := make([]client.Audience, 0, len(c.Audiences))
	for _, a := range c.Audiences {
		aud, err := client.NewAudience(a)
		if err != nil {
			return nil, fmt.Errorf("invalid audience '%s': %w", a, err)
		}
		audiences = append(audiences, aud)
	}

	clientID, err := client.NewClientID(c.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client_id: %w", err)
	}

	secret, err := client.NewEncryptedSecret(c.EncryptedSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted secret: %w", err)
	}

	name, err := client.NewClientName(c.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid client name: %w", err)
	}

	clientInternalID, err := client.NewClientInternalID(c.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid client id: %w", err)
	}

	return client.NewClient(
		&clientInternalID,
		clientID,
		secret,
		name,
		audiences,
		poolID,
		c.CreatedAt,
		c.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.AppClient to a slice of domain client.Client
func toDomainList(clients []*ent.AppClient) ([]*client.Client, error) {
	result := make([]*client.Client, 0, len(clients))
	for _, c := range clients {
		domain, err := toDomain(c)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}

// toFullDomain converts an ent.AppClient with edges to a FullClient
func toFullDomain(c *ent.AppClient) (*repo.FullClient, error) {
	if c == nil {
		return nil, fmt.Errorf("client entity is nil")
	}

	domainClient, err := toDomain(c)
	if err != nil {
		return nil, err
	}

	var poolDomain *pool.Pool
	if c.Edges.Pool != nil {
		poolDomain, err = poolToDomain(c.Edges.Pool)
		if err != nil {
			return nil, fmt.Errorf("invalid pool: %w", err)
		}
	}

	return &repo.FullClient{
		Client: domainClient,
		Pool:   poolDomain,
	}, nil
}

// poolToDomain converts an ent.Pool to a domain pool.Pool
func poolToDomain(p *ent.Pool) (*pool.Pool, error) {
	if p == nil {
		return nil, fmt.Errorf("pool entity is nil")
	}

	poolID, err := pool.NewPoolID(p.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	name, err := pool.NewPoolName(p.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid pool name: %w", err)
	}

	var description pool.PoolDescription
	if p.Description != "" {
		description, err = pool.NewPoolDescription(p.Description)
		if err != nil {
			return nil, fmt.Errorf("invalid pool description: %w", err)
		}
	}

	var issuer pool.Issuer
	if p.Issuer != "" {
		issuer, err = pool.NewIssuer(p.Issuer)
		if err != nil {
			return nil, fmt.Errorf("invalid pool issuer: %w", err)
		}
	}

	poolInternalID, err := pool.NewPoolInternalID(p.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool id: %w", err)
	}

	return pool.NewPool(
		&poolInternalID,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}
