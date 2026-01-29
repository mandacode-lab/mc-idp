package signingkey

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// signingKeyRepository implements [repo.SigningKeyRepository].
type signingKeyRepository struct {
	client *ent.Client
}

// NewSigningKeyRepository creates a new SigningKeyRepository.
func NewSigningKeyRepository(client *ent.Client) repo.SigningKeyRepository {
	return &signingKeyRepository{
		client: client,
	}
}
