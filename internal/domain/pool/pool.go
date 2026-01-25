package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type PoolInternalID string

func (i PoolInternalID) String() string {
	return string(i)
}

type PoolID string

func (p PoolID) String() string {
	return string(p)
}

type PoolName string

func (p PoolName) String() string {
	return string(p)
}

type PoolDescription string

func (p PoolDescription) String() string {
	return string(p)
}

type Issuer string

func (i Issuer) String() string {
	return string(i)
}

type Pool struct {
	id          PoolInternalID
	poolID      PoolID
	name        PoolName
	description PoolDescription
	attributes  map[attr.AttributeID]PoolAttribute
	issuer      Issuer
	createdAt   time.Time
	updatedAt   time.Time
}

func NewPool(
	internalID PoolInternalID,
	poolID PoolID,
	name PoolName,
	description PoolDescription,
	attributes []PoolAttribute,
	issuer Issuer,
	createdAt time.Time,
	updatedAt time.Time,
) *Pool {
	// Convert slice to map
	attrMap := make(map[attr.AttributeID]PoolAttribute)
	for _, attr := range attributes {
		attrMap[attr.AttributeID()] = attr
	}

	return &Pool{
		id:          internalID,
		poolID:      poolID,
		name:        name,
		description: description,
		attributes:  attrMap,
		issuer:      issuer,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (p *Pool) InternalID() PoolInternalID   { return p.id }
func (p *Pool) PoolID() PoolID               { return p.poolID }
func (p *Pool) Name() PoolName               { return p.name }
func (p *Pool) Description() PoolDescription { return p.description }
func (p *Pool) Attributes() map[attr.AttributeID]PoolAttribute {
	return p.attributes
}
func (p *Pool) Issuer() Issuer       { return p.issuer }
func (p *Pool) CreatedAt() time.Time { return p.createdAt }
func (p *Pool) UpdatedAt() time.Time { return p.updatedAt }
