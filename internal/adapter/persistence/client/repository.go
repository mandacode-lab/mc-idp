package client

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.ClientRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new client repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.ClientRepository.
var _ repo.ClientRepository = (*Repository)(nil)
