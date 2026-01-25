package user

import (
	"time"

	appuser "github.com/mandacode-com/mandacode-idp/internal/application/user"
)

type UserAttributeView struct {
	AttributeID string    `json:"attribute_id"`
	Value       string    `json:"value"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserView struct {
	ID         string                       `json:"id"`
	Subject    string                       `json:"subject"`
	PoolID     string                       `json:"pool_id"`
	Roles      []string                     `json:"roles"`
	Attributes map[string]UserAttributeView `json:"attributes"`
	CreatedAt  time.Time                    `json:"created_at"`
	UpdatedAt  time.Time                    `json:"updated_at"`
}

func NewUserFromApplication(u appuser.UserView) UserView {
	attrs := make(map[string]UserAttributeView)
	for k, v := range u.Attributes {
		attrs[k] = UserAttributeView{
			AttributeID: v.AttributeID,
			Value:       string(v.Value),
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
		}
	}

	return UserView{
		ID:         u.ID,
		Subject:    u.Subject,
		PoolID:     u.PoolID,
		Roles:      u.Roles,
		Attributes: attrs,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}
