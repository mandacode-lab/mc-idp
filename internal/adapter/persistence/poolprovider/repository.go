package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.PoolProviderRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new pool provider repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.PoolProviderRepository.
var _ repo.PoolProviderRepository = (*Repository)(nil)
