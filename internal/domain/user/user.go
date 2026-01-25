package user

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type User struct {
	id         UserInternalID
	subject    Subject
	poolID     pool.PoolInternalID
	roles      []Role
	attributes map[attr.AttributeInternalID]UserAttribute
	createdAt  time.Time
	updatedAt  time.Time
}

func NewUser(
	internalID UserInternalID,
	subject Subject,
	poolID pool.PoolInternalID,
	roles []Role,
	attributes map[attr.AttributeInternalID]UserAttribute,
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

// Getters
func (u *User) InternalID() UserInternalID                             { return u.id }
func (u *User) Subject() Subject                                       { return u.subject }
func (u *User) PoolID() pool.PoolInternalID                            { return u.poolID }
func (u *User) Roles() []Role                                          { return u.roles }
func (u *User) Attributes() map[attr.AttributeInternalID]UserAttribute { return u.attributes }
func (u *User) CreatedAt() time.Time                                   { return u.createdAt }
func (u *User) UpdatedAt() time.Time                                   { return u.updatedAt }

type UserInternalID string

func (i UserInternalID) String() string {
	return string(i)
}

func NewUserInternalID(value string) (UserInternalID, error) {
	if value == "" {
		return "", errors.New("user internal ID cannot be empty")
	}
	return UserInternalID(value), nil
}

type Subject string

func (s Subject) String() string {
	return string(s)
}

func NewSubject(value string) (Subject, error) {
	if value == "" {
		return "", errors.New("subject cannot be empty")
	}
	return Subject(value), nil
}

type Role string

func (r Role) String() string {
	return string(r)
}

func NewRole(value string) (Role, error) {
	if value == "" {
		return "", errors.New("role cannot be empty")
	}
	return Role(value), nil
}
