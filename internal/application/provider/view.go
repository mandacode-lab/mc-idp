package provider

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

type ProviderView struct {
	ID        string
	Name      string
	Type      string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
	OIDC      *OIDCProviderView
}

type OIDCProviderView struct {
	IssuerURL   string
	ClientID    string
	RedirectURI string
	Scopes      []string
}

func NewProviderFromDomain(p *provider.Provider) ProviderView {
	view := ProviderView{
		ID:        string(p.ProviderID()),
		Name:      string(p.Name()),
		Type:      string(p.Provider()),
		Enabled:   p.Enabled(),
		CreatedAt: p.CreatedAt(),
		UpdatedAt: p.UpdatedAt(),
	}

	if oidc := p.OIDC(); oidc != nil {
		view.OIDC = &OIDCProviderView{
			IssuerURL:   oidc.IssuerURL().String(),
			ClientID:    oidc.ClientID().String(),
			RedirectURI: oidc.RedirectURI().String(),
			Scopes:      scopesToStrings(oidc.Scopes()),
		}
	}

	return view
}

func scopesToStrings(scopes []provider.Scope) []string {
	result := make([]string, len(scopes))
	for i, s := range scopes {
		result[i] = s.String()
	}
	return result
}

func NewProviderSliceFromDomain(providers []*provider.Provider) []ProviderView {
	views := make([]ProviderView, len(providers))
	for i, p := range providers {
		views[i] = NewProviderFromDomain(p)
	}
	return views
}
