package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// PoolProviderRepository implements [repo.PoolProviderRepository].
type PoolProviderRepository struct {
	client *ent.Client
}

// NewPoolProviderRepository creates a new PoolProviderRepository.
func NewPoolProviderRepository(client *ent.Client) repo.PoolProviderRepository {
	return &PoolProviderRepository{
		client: client,
	}
}
