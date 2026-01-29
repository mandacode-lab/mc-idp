package user

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type userRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) repo.UserRepository {
	return &userRepository{
		client: client,
	}
}
