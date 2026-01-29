package pool

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

func toDomain(p *ent.Pool) *pool.Pool {
	if p == nil {
		return nil
	}

	var id *pool.PoolInternalID
	if p.ID != 0 {
		id = new(pool.PoolInternalID)
		*id = pool.PoolInternalID(p.ID)
	}

	poolID, _ := pool.NewPoolID(p.PoolID)
	name, _ := pool.NewPoolName(p.Name)
	var description pool.PoolDescription
	if p.Description != "" {
		description, _ = pool.NewPoolDescription(p.Description)
	}
	var issuer pool.Issuer
	if p.Issuer != "" {
		issuer, _ = pool.NewIssuer(p.Issuer)
	}

	return pool.NewPool(
		id,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	)
}

func toDomainList(pools []*ent.Pool) []*pool.Pool {
	result := make([]*pool.Pool, len(pools))
	for i, p := range pools {
		result[i] = toDomain(p)
	}
	return result
}
