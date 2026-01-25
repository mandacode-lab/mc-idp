package pool

import (
	"time"

	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolAttributeView struct {
	AttributeID string `json:"attribute_id"`
	Required    bool   `json:"required"`
	Mutable     bool   `json:"mutable"`
}

type PoolView struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Issuer      string    `json:"issuer"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewPoolFromApplication(p apppool.PoolView) PoolView {
	return PoolView{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Issuer:      p.Issuer,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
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
