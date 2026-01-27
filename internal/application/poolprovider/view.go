package poolprovider

import (
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
)

type PoolProviderView struct {
	PoolID     string    `json:"pool_id"`
	ProviderID string    `json:"provider_id"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ProfileMappingView struct {
	ProfileField  string `json:"profile_field"`
	ProviderClaim string `json:"provider_claim"`
	IsRequired    bool   `json:"is_required"`
}

func NewPoolProviderFromDomain(pp *poolprovider.PoolProvider) PoolProviderView {
	return PoolProviderView{
		PoolID:     fmt.Sprintf("%d", pp.PoolID()),
		ProviderID: fmt.Sprintf("%d", pp.ProviderID()),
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
