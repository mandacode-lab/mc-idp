package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type User struct {
	id         InternalUserID
	subject    Subject
	poolID     pool.PoolID
	roles      []Role
	attributes map[attr.AttributeID]UserAttribute
	createdAt  time.Time
	updatedAt  time.Time
}

func NewUser(
	internalID InternalUserID,
	subject Subject,
	poolID pool.PoolID,
	roles []Role,
	attributes map[attr.AttributeID]UserAttribute,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:         internalID,
		subject:    subject,
		poolID:     poolID,
		roles:      roles,
		attributes: attributes,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (u *User) InternalID() InternalUserID                     { return u.id }
func (u *User) Subject() Subject                               { return u.subject }
func (u *User) PoolID() pool.PoolID                            { return u.poolID }
func (u *User) Roles() []Role                                  { return u.roles }
func (u *User) Attributes() map[attr.AttributeID]UserAttribute { return u.attributes }
func (u *User) CreatedAt() time.Time                           { return u.createdAt }
func (u *User) UpdatedAt() time.Time                           { return u.updatedAt }
