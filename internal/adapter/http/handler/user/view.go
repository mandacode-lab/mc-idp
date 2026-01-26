package user

import (
	appuser "github.com/mandacode-com/mandacode-idp/internal/application/user"
)

type UserView struct {
	ID        string   `json:"id"`
	Subject   string   `json:"subject"`
	PoolID    string   `json:"pool_id"`
	Roles     []string `json:"roles"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

func NewUserFromApplication(u appuser.UserView) UserView {
	return UserView{
		Subject:   u.Subject,
		PoolID:    u.PoolID,
		Roles:     u.Roles,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: u.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
