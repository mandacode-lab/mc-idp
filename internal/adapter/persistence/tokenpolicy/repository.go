package tokenpolicy

import (
	"github.com/mandacode-com/mandacode-idp/ent"
)

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{
		client: client,
	}
}
