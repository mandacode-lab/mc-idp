package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type Pool struct {
	id          PoolID
	name        PoolName
	description PoolDescription
	audiences   []domain.Audience
	attributes  map[attr.AttributeID]PoolAttribute
	issuer      Issuer
	createdAt   time.Time
	updatedAt   time.Time
}

func NewPool(
	id PoolID,
	name PoolName,
	description PoolDescription,
	audiences []domain.Audience,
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
		id:          id,
		name:        name,
		description: description,
		audiences:   audiences,
		attributes:  attrMap,
		issuer:      issuer,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (p *Pool) ID() PoolID                   { return p.id }
func (p *Pool) Name() PoolName               { return p.name }
func (p *Pool) Description() PoolDescription { return p.description }
func (p *Pool) Audiences() []domain.Audience { return p.audiences }
func (p *Pool) Attributes() []PoolAttribute {
	attrs := make([]PoolAttribute, 0, len(p.attributes))
	for _, attr := range p.attributes {
		attrs = append(attrs, attr)
	}
	return attrs
}
func (p *Pool) Issuer() Issuer               { return p.issuer }
func (p *Pool) CreatedAt() time.Time         { return p.createdAt }
func (p *Pool) UpdatedAt() time.Time         { return p.updatedAt }
