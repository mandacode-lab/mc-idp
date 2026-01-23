package attr

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.AttributeRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new attribute repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.AttributeRepository.
var _ repo.AttributeRepository = (*Repository)(nil)
