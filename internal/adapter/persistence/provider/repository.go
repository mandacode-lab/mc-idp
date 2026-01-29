package provider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// providerRepository implements [repo.ProviderRepository].
type providerRepository struct {
	client *ent.Client
}

// NewProviderRepository creates a new ProviderRepository.
func NewProviderRepository(client *ent.Client) repo.ProviderRepository {
	return &providerRepository{
		client: client,
	}
}
