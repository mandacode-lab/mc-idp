package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type Pool struct {
	id          InternalPoolID
	poolID      PoolID
	name        PoolName
	description PoolDescription
	attributes  map[attr.AttributeID]PoolAttribute
	issuer      Issuer
	createdAt   time.Time
	updatedAt   time.Time
}

func NewPool(
	internalID InternalPoolID,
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

func (p *Pool) InternalID() InternalPoolID   { return p.id }
func (p *Pool) PoolID() PoolID               { return p.poolID }
func (p *Pool) Name() PoolName               { return p.name }
func (p *Pool) Description() PoolDescription { return p.description }
func (p *Pool) Attributes() map[attr.AttributeID]PoolAttribute {
	return p.attributes
}
func (p *Pool) Issuer() Issuer       { return p.issuer }
func (p *Pool) CreatedAt() time.Time { return p.createdAt }
func (p *Pool) UpdatedAt() time.Time { return p.updatedAt }
