package oauthclientval

import (
	"errors"

	"github.com/google/uuid"
)

var ErrInvalidClientAppID = errors.New("invalid client app ID")

type ClientAppID struct {
	value uuid.UUID
}

func NewClientAppID(value uuid.UUID) ClientAppID {
	return ClientAppID{value: value}
}

func ParseClientAppID(value string) (ClientAppID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return ClientAppID{}, ErrInvalidClientAppID
	}
	return ClientAppID{value: parsed}, nil
}

func (cid ClientAppID) Value() uuid.UUID {
	return cid.value
}

func (cid ClientAppID) String() string {
	return cid.value.String()
}