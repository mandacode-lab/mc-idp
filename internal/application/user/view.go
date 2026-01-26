package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserView struct {
	Subject   string
	PoolID    string
	Roles     []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUserFromDomain(u *user.User) UserView {
	roles := make([]string, len(u.Roles()))
	for i, r := range u.Roles() {
		roles[i] = string(r)
	}

	return UserView{
		Subject:   u.Subject().String(),
		PoolID:    u.PoolID().String(),
		Roles:     roles,
		CreatedAt: u.CreatedAt(),
		UpdatedAt: u.UpdatedAt(),
	}
}

func NewUserSliceFromDomain(users []*user.User) []UserView {
	views := make([]UserView, len(users))
	for i, u := range users {
		views[i] = NewUserFromDomain(u)
	}
	return views
}
