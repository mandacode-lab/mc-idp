package pool

import (
	"errors"
	"time"
)

type Pool struct {
	id          *PoolInternalID
	poolID      PoolID
	name        PoolName
	description PoolDescription
	issuer      Issuer
	createdAt   time.Time
	updatedAt   time.Time
}

func NewPool(
	internalID *PoolInternalID,
	poolID PoolID,
	name PoolName,
	description PoolDescription,
	issuer Issuer,
	createdAt time.Time,
	updatedAt time.Time,
) *Pool {
	return &Pool{
		id:          internalID,
		poolID:      poolID,
		name:        name,
		description: description,
		issuer:      issuer,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (p *Pool) ID() *PoolInternalID          { return p.id }
func (p *Pool) PoolID() PoolID               { return p.poolID }
func (p *Pool) Name() PoolName               { return p.name }
func (p *Pool) Description() PoolDescription { return p.description }
func (p *Pool) Issuer() Issuer               { return p.issuer }
func (p *Pool) CreatedAt() time.Time         { return p.createdAt }
func (p *Pool) UpdatedAt() time.Time         { return p.updatedAt }

type PoolInternalID int64

func (i PoolInternalID) Int64() int64 {
	return int64(i)
}

func NewPoolInternalID(value int64) (PoolInternalID, error) {
	if value <= 0 {
		return 0, errors.New("pool internal ID must be positive")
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
