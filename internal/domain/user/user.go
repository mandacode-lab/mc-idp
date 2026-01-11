package user

import (
	"time"
)

type User struct {
	id        UserID
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(
	id UserID,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:        id,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (u *User) ID() UserID           { return u.id }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }
