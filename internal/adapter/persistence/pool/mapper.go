package pool

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// toDomain converts an ent.Pool to a domain pool.Pool.
func toDomain(e *ent.Pool) *pool.Pool {
	if e == nil {
		return nil
	}

	audiences := make([]domain.Audience, len(e.Audiences))
	for i, a := range e.Audiences {
		audiences[i] = domain.Audience(a)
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
		pool.PoolID(e.ID),
		pool.PoolName(e.Name),
		pool.PoolDescription(e.Description),
		audiences,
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

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []domain.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}
