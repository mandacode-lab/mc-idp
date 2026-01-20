package pool

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

type Service struct {
	poolRepo     repo.PoolRepository
	poolAttrRepo repo.PoolAttributeRepository
	attrRepo     repo.AttributeRepository
	randGen      rand.Generator
}

func NewService(
	poolRepo repo.PoolRepository,
	poolAttrRepo repo.PoolAttributeRepository,
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) service.PoolService {
	return &Service{
		poolRepo:     poolRepo,
		poolAttrRepo: poolAttrRepo,
		attrRepo:     attrRepo,
		randGen:      randGen,
	}
}
