package user

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.UserService = (*Service)(nil)

type Service struct {
	userRepo repo.UserRepository
}

func NewService(userRepo repo.UserRepository) *Service {
	return &Service{
		userRepo: userRepo,
	}
}
