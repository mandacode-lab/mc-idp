package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type TokenPolicyView struct {
	PolicyID     string
	PoolID       string
	Name         string
	TokenType    string
	Audiences    []string
	Duration     int64 // Duration in seconds
	CurrentKeyID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewTokenPolicyFromDomain(p *tokenpolicy.TokenPolicy, poolID string) TokenPolicyView {
	audiences := make([]string, len(p.Audiences()))
	for i, a := range p.Audiences() {
		audiences[i] = a.String()
	}

	return TokenPolicyView{
		PolicyID:     p.PolicyID().String(),
		PoolID:       poolID,
		Name:         p.Name().String(),
		TokenType:    p.TokenType().String(),
		Audiences:    audiences,
		Duration:     int64(p.Duration().Seconds()),
		CurrentKeyID: p.CurrentKeyID().String(),
		CreatedAt:    p.CreatedAt(),
		UpdatedAt:    p.UpdatedAt(),
	}
}
