package pool

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type PoolInternalID string

func (i PoolInternalID) String() string {
	return string(i)
}

func NewPoolInternalID(value string) (PoolInternalID, error) {
	if value == "" {
		return "", errors.New("pool internal ID cannot be empty")
	}
	return PoolInternalID(value), nil
}

type PoolID string

func (p PoolID) String() string {
	return string(p)
}

func NewPoolID(value string) (PoolID, error) {
	if value == "" {
		return "", errors.New("pool ID cannot be empty")
	}
	return PoolID(value), nil
}

type PoolName string

func (p PoolName) String() string {
	return string(p)
}

func NewPoolName(value string) (PoolName, error) {
	if value == "" {
		return "", errors.New("pool name cannot be empty")
	}
	return PoolName(value), nil
}

type PoolDescription string

func (p PoolDescription) String() string {
	return string(p)
}

func NewPoolDescription(value string) (PoolDescription, error) {
	// Description can be empty
	return PoolDescription(value), nil
}

type Issuer string

func (i Issuer) String() string {
	return string(i)
}

func NewIssuer(value string) (Issuer, error) {
	if value == "" {
		return "", errors.New("issuer cannot be empty")
	}
	return Issuer(value), nil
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
