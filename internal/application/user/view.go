package user

import (
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserView struct {
	Subject   string
	PoolID    string
	Providers []ProviderView
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ProviderView struct {
	ProviderID  string
	ProviderUID string
}

func NewUserFromDomain(u *user.User, p *pool.Pool) UserView {
	providers := make([]ProviderView, len(u.Providers()))
	for i, up := range u.Providers() {
		providers[i] = ProviderView{
			ProviderID:  fmt.Sprintf("%d", up.ProviderID()),
			ProviderUID: up.ProviderUID().String(),
		}
	}

	return UserView{
		Subject:   u.Subject().String(),
		PoolID:    p.PoolID().String(),
		Providers: providers,
		CreatedAt: u.CreatedAt(),
		UpdatedAt: u.UpdatedAt(),
	}
}

func NewUserSliceFromDomain(users []*user.User, pools []*pool.Pool) []UserView {
	views := make([]UserView, len(users))
	for i, u := range users {
		views[i] = NewUserFromDomain(u, pools[i])
	}
	return views
}
