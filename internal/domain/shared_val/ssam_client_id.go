package sharedval

import (
	"errors"
)

var ErrInvalidClientID = errors.New("invalid client ID")

type SSAMClientID struct {
	value string
}

func NewSSAMClientID(value string) SSAMClientID {
	return SSAMClientID{value: value}
}

func ParseSSAMClientID(value string) (SSAMClientID, error) {
	if value == "" {
		return SSAMClientID{}, ErrInvalidClientID
	}
	return SSAMClientID{value: value}, nil
}

func (cid SSAMClientID) Value() string {
	return cid.value
}

func (cid SSAMClientID) String() string {
	return cid.value
}
