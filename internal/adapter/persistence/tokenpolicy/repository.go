package tokenpolicy

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// TokenPolicyRepository implements [repo.TokenPolicyRepository].
type TokenPolicyRepository struct {
	client *ent.Client
}

// NewTokenPolicyRepository creates a new TokenPolicyRepository.
func NewTokenPolicyRepository(client *ent.Client) repo.TokenPolicyRepository {
	return &TokenPolicyRepository{
		client: client,
	}
}
