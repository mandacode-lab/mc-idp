package pool

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type poolRepository struct {
	client *ent.Client
}

func NewPoolRepository(client *ent.Client) repo.PoolRepository {
	return &poolRepository{
		client: client,
	}
}
