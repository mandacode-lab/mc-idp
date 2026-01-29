package provider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// ProviderRepository implements [repo.ProviderRepository].
type ProviderRepository struct {
	client *ent.Client
}

// NewProviderRepository creates a new ProviderRepository.
func NewProviderRepository(client *ent.Client) repo.ProviderRepository {
	return &ProviderRepository{
		client: client,
	}
}
