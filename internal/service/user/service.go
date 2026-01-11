package user

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type service struct {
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
) UseCase {
	return &service{
		userRepo:     userRepo,
		userAttrRepo: userAttrRepo,
		attrRepo:     attrRepo,
		randGen:      randGen,
	}
}
