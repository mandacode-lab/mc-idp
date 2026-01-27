package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolView struct {
	ID          string
	Name        string
	Description string
	Issuer      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewPoolFromDomain(p *pool.Pool) PoolView {
	return PoolView{
		ID:          p.PoolID().String(),
		Name:        p.Name().String(),
		Description: p.Description().String(),
		Issuer:      p.Issuer().String(),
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
