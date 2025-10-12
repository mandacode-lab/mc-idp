package vo

import (
	"github.com/google/uuid"
)

type UserInfoPublicID struct {
	value uuid.UUID
}

func NewUserInfoPublicID(value uuid.UUID) UserInfoPublicID {
	return UserInfoPublicID{value: value}
}

func (id UserInfoPublicID) Value() uuid.UUID {
	return id.value
}

func (id UserInfoPublicID) String() string {
	return id.value.String()
}

func ParseUserInfoPublicID(s string) (UserInfoPublicID, error) {
	uuid, err := uuid.Parse(s)
	if err != nil {
		return UserInfoPublicID{}, err
	}
	return NewUserInfoPublicID(uuid), nil
}
