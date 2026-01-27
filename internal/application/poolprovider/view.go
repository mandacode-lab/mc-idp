package poolprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type PoolProviderView struct {
	PoolID           string                  `json:"pool_id"`
	ProviderID       string                  `json:"provider_id"`
	Enabled          bool                    `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefView `json:"claim_definitions"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
}

type ClaimDefView struct {
	ClaimKey    string `json:"claim_key"`
	ClaimTarget string `json:"claim_target"`
	ClaimFormat string `json:"claim_format"`
	Required    bool   `json:"required"`
}

type ProfileMappingView struct {
	ProfileField  string `json:"profile_field"`
	ProviderClaim string `json:"provider_claim"`
	IsRequired    bool   `json:"is_required"`
}

func NewPoolProviderView(
	pp *poolprovider.PoolProvider,
	poolID pool.PoolID,
	providerID provider.ProviderID,
) PoolProviderView {
	claimDefs := make(map[string]ClaimDefView)
	for k, v := range pp.ClaimDefinitions() {
		claimDefs[k.String()] = ClaimDefView{
			ClaimKey:    v.ClaimKey().String(),
			ClaimTarget: v.ClaimTarget().String(),
			ClaimFormat: v.ClaimFormat().String(),
			Required:    v.Required(),
		}
	}

	return PoolProviderView{
		PoolID:           poolID.String(),
		ProviderID:       providerID.String(),
		Enabled:          pp.Enabled(),
		ClaimDefinitions: claimDefs,
		CreatedAt:        pp.CreatedAt(),
		UpdatedAt:        pp.UpdatedAt(),
	}
}
