package sharedval

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidServiceID = errors.New("invalid service ID")

type ServiceID struct {
	value uuid.UUID
}

func NewServiceID(value uuid.UUID) ServiceID {
	return ServiceID{value: value}
}

func ParseServiceID(value string) (ServiceID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return ServiceID{}, ErrInvalidServiceID
	}
	return ServiceID{value: parsed}, nil
}

func (sid ServiceID) Value() uuid.UUID {
	return sid.value
}

func (sid ServiceID) String() string {
	return sid.value.String()
}
