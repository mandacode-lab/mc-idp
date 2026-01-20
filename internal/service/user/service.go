package user

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.UserService = (*Service)(nil)

type Service struct {
	userRepo     repo.UserRepository
	userAttrRepo repo.UserAttributeRepository
	attrRepo     repo.AttributeRepository
	randGen      rand.Generator
}

func NewService(
	userRepo repo.UserRepository,
	userAttrRepo repo.UserAttributeRepository,
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) service.UserService {
	return &Service{
		userRepo:     userRepo,
		userAttrRepo: userAttrRepo,
		attrRepo:     attrRepo,
		randGen:      randGen,
	}
}
