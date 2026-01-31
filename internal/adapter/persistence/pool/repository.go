package pool

import (
	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type poolRepository struct {
	client *ent.Client
}

func NewPoolRepository(client *ent.Client) repo.PoolRepository {
	return &poolRepository{
		client: client,
	}
}
