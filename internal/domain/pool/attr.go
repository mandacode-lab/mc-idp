package pool

import "github.com/mandacode-com/mandacode-idp/internal/domain/attr"

type PoolAttribute struct {
	attributeID attr.AttributeID
	required    bool
	mutable     bool
}

func NewPoolAttribute(
	attributeID attr.AttributeID,
	required bool,
	mutable bool,
) *PoolAttribute {
	return &PoolAttribute{
		attributeID: attributeID,
		required:    required,
		mutable:     mutable,
	}
}

func (pa *PoolAttribute) AttributeID() attr.AttributeID { return pa.attributeID }
func (pa *PoolAttribute) Required() bool                { return pa.required }
func (pa *PoolAttribute) Mutable() bool                 { return pa.mutable }
