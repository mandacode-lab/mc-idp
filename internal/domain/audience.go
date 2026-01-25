package domain

import (
	"errors"
)

type Audience string

func (a Audience) String() string {
	return string(a)
}

func NewAudience(value string) (Audience, error) {
	if value == "" {
		return "", errors.New("audience cannot be empty")
	}
	return Audience(value), nil
}
