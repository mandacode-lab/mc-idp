package provider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.ProviderRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new provider repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.ProviderRepository.
var _ repo.ProviderRepository = (*Repository)(nil)
