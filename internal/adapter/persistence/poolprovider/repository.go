package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// poolProviderRepository implements [repo.PoolProviderRepository].
type poolProviderRepository struct {
	client *ent.Client
}

// NewPoolProviderRepository creates a new PoolProviderRepository.
func NewPoolProviderRepository(client *ent.Client) repo.PoolProviderRepository {
	return &poolProviderRepository{
		client: client,
	}
}
