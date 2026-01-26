package poolprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
)

type PoolProviderView struct {
	PoolID     string
	ProviderID string
	Enabled    bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewPoolProviderFromDomain(pp *poolprovider.PoolProvider) PoolProviderView {
	return PoolProviderView{
		PoolID:     string(pp.PoolID()),
		ProviderID: string(pp.ProviderID()),
		Enabled:    pp.Enabled(),
		CreatedAt:  pp.CreatedAt(),
		UpdatedAt:  pp.UpdatedAt(),
	}
}

func NewPoolProviderSliceFromDomain(pps []*poolprovider.PoolProvider) []PoolProviderView {
	views := make([]PoolProviderView, len(pps))
	for i, pp := range pps {
		views[i] = NewPoolProviderFromDomain(pp)
	}
	return views
}
