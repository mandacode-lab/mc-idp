package vo

import (
	"strconv"
)

type OAuthClientID struct {
	value int64
}

func NewOAuthClientID(value int64) OAuthClientID {
	return OAuthClientID{value: value}
}

func (id OAuthClientID) Value() int64 {
	return id.value
}

func (id OAuthClientID) String() string {
	return strconv.FormatInt(id.value, 10)
}
