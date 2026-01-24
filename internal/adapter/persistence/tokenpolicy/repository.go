package tokenpolicy

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) repo.TokenPolicyRepository {
	return &Repository{
		client: client,
	}
}
