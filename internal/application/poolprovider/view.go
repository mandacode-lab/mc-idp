package poolprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
)

type PoolProviderView struct {
	PoolID            string
	ProviderID        string
	Enabled           bool
	AttributeMappings []AttributeMappingView
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type AttributeMappingView struct {
	AttributeID      string
	ProviderAttrName string
}

func NewPoolProviderFromDomain(pp *poolprovider.PoolProvider) PoolProviderView {
	mappings := make([]AttributeMappingView, 0, len(pp.Mappings()))
	for _, mapping := range pp.Mappings() {
		mappings = append(mappings, AttributeMappingView{
			AttributeID:      string(mapping.AttributeID()),
			ProviderAttrName: string(mapping.ProviderAttrName()),
		})
	}

	return PoolProviderView{
		PoolID:            string(pp.PoolID()),
		ProviderID:        string(pp.ProviderID()),
		Enabled:           pp.Enabled(),
		AttributeMappings: mappings,
		CreatedAt:         pp.CreatedAt(),
		UpdatedAt:         pp.UpdatedAt(),
	}
}

func NewPoolProviderSliceFromDomain(pps []*poolprovider.PoolProvider) []PoolProviderView {
	views := make([]PoolProviderView, len(pps))
	for i, pp := range pps {
		views[i] = NewPoolProviderFromDomain(pp)
	}
	return views
}
