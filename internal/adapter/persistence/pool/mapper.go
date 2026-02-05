package pool

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
)

func toDomain(p *ent.Pool) (*pool.Pool, error) {
	if p == nil {
		return nil, fmt.Errorf("pool entity is nil")
	}

	var id *pool.PoolInternalID
	if p.ID != 0 {
		poolInternalID, err := pool.NewPoolInternalID(p.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid pool id: %w", err)
		}
		id = &poolInternalID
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

	return pool.NewPool(
		id,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}

func toDomainList(pools []*ent.Pool) ([]*pool.Pool, error) {
	result := make([]*pool.Pool, 0, len(pools))
	for _, p := range pools {
		domain, err := toDomain(p)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}
