package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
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

type UserAttributeView struct {
	AttributeID   string
	AttributeName string
	DataType      string
	Value         []byte
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UserProfileView struct {
	UserView
	Attributes map[string]UserAttributeView
}

// NewUserAttributeViewFromDomain creates a UserAttributeView from domain entities.
func NewUserAttributeViewFromDomain(ua user.UserAttribute, a attr.Attribute) UserAttributeView {
	return UserAttributeView{
		AttributeID:   a.AttributeID().String(),
		AttributeName: a.Name().String(),
		DataType:      a.DataType().String(),
		Value:         []byte(ua.Value().String()),
		CreatedAt:     ua.CreatedAt(),
		UpdatedAt:     ua.UpdatedAt(),
	}
}

// NewUserProfileFromDomain creates a UserProfileView from domain entities.
func NewUserProfileFromDomain(u *user.User, attributes map[attr.AttributeInternalID]attr.Attribute) UserProfileView {
	attrs := make(map[string]UserAttributeView)
	for internalID, userAttr := range u.Attributes() {
		if attribute, exists := attributes[internalID]; exists {
			key := attribute.AttributeID().String()
			attrs[key] = NewUserAttributeViewFromDomain(userAttr, attribute)
		}
	}

	return UserProfileView{
		UserView:   NewUserFromDomain(u),
		Attributes: attrs,
	}
}
