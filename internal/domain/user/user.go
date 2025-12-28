package user

import (
	"time"
)

type User struct {
	id        UserID
	info      *UserInfo
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(
	id UserID,
	info *UserInfo,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:        id,
		info:      info,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (u *User) ID() UserID           { return u.id }
func (u *User) Info() *UserInfo      { return u.info }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }
