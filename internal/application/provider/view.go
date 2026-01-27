package provider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ProviderView struct {
	ID        string
	Name      string
	Type      string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewProviderFromDomain(p *provider.Provider) ProviderView {
	return ProviderView{
		ID:        string(p.ProviderID()),
		Name:      string(p.Name()),
		Type:      string(p.Provider()),
		Enabled:   p.Enabled(),
		CreatedAt: p.CreatedAt(),
		UpdatedAt: p.UpdatedAt(),
	}
}

func NewProviderSliceFromDomain(providers []*provider.Provider) []ProviderView {
	views := make([]ProviderView, len(providers))
	for i, p := range providers {
		views[i] = NewProviderFromDomain(p)
	}
	return views
}
