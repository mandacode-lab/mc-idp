package pool

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// toDomain converts an ent.Pool to a domain pool.Pool.
func toDomain(e *ent.Pool) *pool.Pool {
	if e == nil {
		return nil
	}

	var attributes []pool.PoolAttribute
	if e.Edges.Attributes != nil {
		attributes = make([]pool.PoolAttribute, len(e.Edges.Attributes))
		for i, pa := range e.Edges.Attributes {
			attributes[i] = *pool.NewPoolAttribute(
				attr.AttributeID(pa.AttributeID),
				pa.Required,
				pa.Mutable,
			)
		}
	}

	return pool.NewPool(
		pool.PoolInternalID(e.ID),
		pool.PoolID(e.PoolID),
		pool.PoolName(e.Name),
		pool.PoolDescription(e.Description),
		attributes,
		pool.Issuer(e.Issuer),
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.Pool to domain pools.
func toDomainList(entities []*ent.Pool) []*pool.Pool {
	result := make([]*pool.Pool, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
