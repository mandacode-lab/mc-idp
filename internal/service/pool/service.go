package pool

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type service struct {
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
) UseCase {
	return &service{
		poolRepo:     poolRepo,
		poolAttrRepo: poolAttrRepo,
		attrRepo:     attrRepo,
		randGen:      randGen,
	}
}
