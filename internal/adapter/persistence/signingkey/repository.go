package signingkey

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// SigningKeyRepository implements [repo.SigningKeyRepository].
type SigningKeyRepository struct {
	client *ent.Client
}

// NewSigningKeyRepository creates a new SigningKeyRepository.
func NewSigningKeyRepository(client *ent.Client) repo.SigningKeyRepository {
	return &SigningKeyRepository{
		client: client,
	}
}
