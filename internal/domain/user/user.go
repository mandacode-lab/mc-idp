package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type User struct {
	id        UserID
	poolID    pool.PoolID
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(
	id UserID,
	poolID pool.PoolID,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:        id,
		poolID:    poolID,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (u *User) ID() UserID           { return u.id }
func (u *User) PoolID() pool.PoolID  { return u.poolID }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }
