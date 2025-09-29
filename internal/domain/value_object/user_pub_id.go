package vo

import (
	"github.com/google/uuid"
)

type UserPublicID struct {
	value uuid.UUID
}

func NewUserPublicID(value uuid.UUID) UserPublicID {
	return UserPublicID{value: value}
}

func (id UserPublicID) Value() uuid.UUID {
	return id.value
}

func (id UserPublicID) String() string {
	return id.value.String()
}

func ParseUserPublicID(s string) (UserPublicID, error) {
	uuid, err := uuid.Parse(s)
	if err != nil {
		return UserPublicID{}, err
	}
	return NewUserPublicID(uuid), nil
}
