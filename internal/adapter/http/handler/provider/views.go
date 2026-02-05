package provider

import appprovider "github.com/mandacode-lab/mc-idp/internal/application/provider"

type OIDCProviderView struct {
	IssuerURL   string   `json:"issuer_url,omitempty"`
	ClientID    string   `json:"client_id,omitempty"`
	RedirectURI string   `json:"redirect_uri,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

func toOIDCProviderView(oidc *appprovider.OIDCProviderView) *OIDCProviderView {
	if oidc == nil {
		return nil
	}
	return &OIDCProviderView{
		IssuerURL:   oidc.IssuerURL,
		ClientID:    oidc.ClientID,
		RedirectURI: oidc.RedirectURI,
		Scopes:      oidc.Scopes,
	}
}
