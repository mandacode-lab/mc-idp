package sharedval

import (
	"errors"
)

var ErrInvalidServiceID = errors.New("invalid service ID")

type ServiceID struct {
	value string
}

func NewServiceID(value string) ServiceID {
	return ServiceID{value: value}
}

func (sid ServiceID) Value() string {
	return sid.value
}

func (sid ServiceID) String() string {
	return sid.value
}
