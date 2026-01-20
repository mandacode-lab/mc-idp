package attr

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.AttributeService = (*Service)(nil)

type Service struct {
	attrRepo repo.AttributeRepository
}

func NewService(attrRepo repo.AttributeRepository) *Service {
	return &Service{
		attrRepo: attrRepo,
	}
}
