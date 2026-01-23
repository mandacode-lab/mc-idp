package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserAttributeView struct {
	AttributeID string
	Value       []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UserView struct {
	ID         string
	Subject    string
	PoolID     string
	Roles      []string
	Attributes map[string]UserAttributeView
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewUserFromDomain(u *user.User) UserView {
	attrs := make(map[string]UserAttributeView)
	for k, v := range u.Attributes() {
		attrs[string(k)] = UserAttributeView{
			AttributeID: string(v.AttributeID()),
			Value:       []byte(v.Value()),
			CreatedAt:   v.CreatedAt(),
			UpdatedAt:   v.UpdatedAt(),
		}
	}

	roles := make([]string, len(u.Roles()))
	for i, r := range u.Roles() {
		roles[i] = string(r)
	}

	return UserView{
		ID:         string(u.InternalID()),
		Subject:    string(u.Subject()),
		PoolID:     string(u.PoolID()),
		Roles:      roles,
		Attributes: attrs,
		CreatedAt:  u.CreatedAt(),
		UpdatedAt:  u.UpdatedAt(),
	}
}

func NewUserSliceFromDomain(users []*user.User) []UserView {
	views := make([]UserView, len(users))
	for i, u := range users {
		views[i] = NewUserFromDomain(u)
	}
	return views
}
