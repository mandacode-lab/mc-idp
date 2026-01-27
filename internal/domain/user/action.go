package user

import (
	"slices"
	"time"
)

func (u *User) AddRole(role Role) {
	u.roles = append(u.roles, role)
	u.updatedAt = time.Now()
}

func (u *User) RemoveRole(role Role) {
	for i, r := range u.roles {
		if r == role {
			u.roles = append(u.roles[:i], u.roles[i+1:]...)
			break
		}
	}
	u.updatedAt = time.Now()
}

func (u *User) HasRole(role Role) bool {
	return slices.Contains(u.roles, role)
}
