package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolAttributeView struct {
	AttributeID string
	Required    bool
	Mutable     bool
}

type PoolView struct {
	ID          string
	Name        string
	Description string
	Audiences   []string
	Issuer      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewPoolAttributeFromDomain(pa *pool.PoolAttribute) PoolAttributeView {
	return PoolAttributeView{
		AttributeID: string(pa.AttributeID()),
		Required:    pa.Required(),
		Mutable:     pa.Mutable(),
	}
}

func NewPoolAttributeSliceFromDomain(attrs []*pool.PoolAttribute) []PoolAttributeView {
	views := make([]PoolAttributeView, len(attrs))
	for i, attr := range attrs {
		views[i] = NewPoolAttributeFromDomain(attr)
	}
	return views
}

func NewPoolFromDomain(p *pool.Pool) PoolView {
	audiences := make([]string, len(p.Audiences()))
	for i, a := range p.Audiences() {
		audiences[i] = string(a)
	}

	return PoolView{
		ID:          string(p.ID()),
		Name:        string(p.Name()),
		Description: string(p.Description()),
		Audiences:   audiences,
		Issuer:      string(p.Issuer()),
		CreatedAt:   p.CreatedAt(),
		UpdatedAt:   p.UpdatedAt(),
	}
}

func NewPoolSliceFromDomain(pools []*pool.Pool) []PoolView {
	views := make([]PoolView, len(pools))
	for i, p := range pools {
		views[i] = NewPoolFromDomain(p)
	}
	return views
}
