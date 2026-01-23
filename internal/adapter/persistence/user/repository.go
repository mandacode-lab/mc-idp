package user

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.UserRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new user repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.UserRepository.
var _ repo.UserRepository = (*Repository)(nil)
