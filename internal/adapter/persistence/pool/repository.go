package pool

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.PoolRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new pool repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.PoolRepository.
var _ repo.PoolRepository = (*Repository)(nil)
