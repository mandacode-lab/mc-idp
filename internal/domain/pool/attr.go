package pool

import "github.com/mandacode-com/mandacode-idp/internal/domain/attr"

type PoolAttribute struct {
	poolID      PoolID
	attributeID attr.AttributeID
	required    bool
	mutable     bool
}

func NewPoolAttribute(
	poolID PoolID,
	attributeID attr.AttributeID,
	required bool,
	mutable bool,
) *PoolAttribute {
	return &PoolAttribute{
		poolID:      poolID,
		attributeID: attributeID,
		required:    required,
		mutable:     mutable,
	}
}

// Getter methods
func (p *PoolAttribute) PoolID() PoolID                { return p.poolID }
func (p *PoolAttribute) AttributeID() attr.AttributeID { return p.attributeID }
func (p *PoolAttribute) Required() bool                { return p.required }
func (p *PoolAttribute) Mutable() bool                 { return p.mutable }
