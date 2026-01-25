package pool

import (
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// toDomain converts an ent.Pool to a domain pool.Pool.
func toDomain(e *ent.Pool) (*pool.Pool, error) {
	if e == nil {
		return nil, errors.New("pool entity is nil")
	}

	var attributes []pool.PoolAttribute
	if e.Edges.Attributes != nil {
		attributes = make([]pool.PoolAttribute, len(e.Edges.Attributes))
		for i, pa := range e.Edges.Attributes {
			attrID, err := attr.NewAttributeID(pa.AttributeID)
			if err != nil {
				return nil, err
			}
			attributes[i] = *pool.NewPoolAttribute(
				attrID,
				pa.Required,
				pa.Mutable,
			)
		}
	}

	internalID, err := pool.NewPoolInternalID(e.ID)
	if err != nil {
		return nil, err
	}

	poolID, err := pool.NewPoolID(e.PoolID)
	if err != nil {
		return nil, err
	}

	name, err := pool.NewPoolName(e.Name)
	if err != nil {
		return nil, err
	}

	description, err := pool.NewPoolDescription(e.Description)
	if err != nil {
		return nil, err
	}

	issuer, err := pool.NewIssuer(e.Issuer)
	if err != nil {
		return nil, err
	}

	return pool.NewPool(
		internalID,
		poolID,
		name,
		description,
		attributes,
		issuer,
		e.CreatedAt,
		e.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.Pool to domain pools.
func toDomainList(entities []*ent.Pool) ([]*pool.Pool, error) {
	result := make([]*pool.Pool, len(entities))
	for i, e := range entities {
		p, err := toDomain(e)
		if err != nil {
			return nil, err
		}
		result[i] = p
	}
	return result, nil
}
