package attr

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type AttributeView struct {
	ID        string
	Name      string
	DataType  string
	System    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAttributeFromDomain(a *attr.Attribute) AttributeView {
	return AttributeView{
		ID:        string(a.AttributeID()),
		Name:      string(a.Name()),
		DataType:  string(a.DataType()),
		System:    a.System(),
		CreatedAt: a.CreatedAt(),
		UpdatedAt: a.UpdatedAt(),
	}
}

func NewAttributeSliceFromDomain(attributes []*attr.Attribute) []AttributeView {
	views := make([]AttributeView, len(attributes))
	for i, a := range attributes {
		views[i] = NewAttributeFromDomain(a)
	}
	return views
}
