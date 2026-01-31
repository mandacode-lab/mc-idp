package user

import (
	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type userRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) repo.UserRepository {
	return &userRepository{
		client: client,
	}
}
