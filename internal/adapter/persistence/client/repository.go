package client

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// ClientRepository implements [repo.ClientRepository].
type ClientRepository struct {
	client *ent.Client
}

// NewClientRepository creates a new ClientRepository.
func NewClientRepository(client *ent.Client) repo.ClientRepository {
	return &ClientRepository{
		client: client,
	}
}
