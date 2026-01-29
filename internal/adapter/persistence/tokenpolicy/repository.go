package tokenpolicy

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// tokenPolicyRepository implements [repo.TokenPolicyRepository].
type tokenPolicyRepository struct {
	client *ent.Client
}

// NewTokenPolicyRepository creates a new TokenPolicyRepository.
func NewTokenPolicyRepository(client *ent.Client) repo.TokenPolicyRepository {
	return &tokenPolicyRepository{
		client: client,
	}
}
