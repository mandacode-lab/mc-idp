package attr

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type service struct {
	attrRepo repo.AttributeRepository
	randGen  rand.Generator
}

func NewService(
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) UseCase {
	return &service{
		attrRepo: attrRepo,
		randGen:  randGen,
	}
}
