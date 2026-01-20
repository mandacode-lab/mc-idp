package attr

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

type Service struct {
	attrRepo repo.AttributeRepository
	randGen  rand.Generator
}

func NewService(
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) service.AttributeService {
	return &Service{
		attrRepo: attrRepo,
		randGen:  randGen,
	}
}
