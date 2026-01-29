package user

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UserRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) repo.UserRepository {
	return &UserRepository{
		client: client,
	}
}
