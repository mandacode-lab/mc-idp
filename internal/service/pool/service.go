package pool

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.PoolService = (*Service)(nil)

type Service struct {
	poolRepo repo.PoolRepository
	randGen  rand.Generator
}

func NewService(poolRepo repo.PoolRepository, randGen rand.Generator) *Service {
	return &Service{
		poolRepo: poolRepo,
		randGen:  randGen,
	}
}
