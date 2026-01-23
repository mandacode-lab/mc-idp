package signingkey

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Repository implements repo.SigningKeyRepository using ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a new signing key repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Ensure Repository implements repo.SigningKeyRepository.
var _ repo.SigningKeyRepository = (*Repository)(nil)
