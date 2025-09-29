package vo

import (
	"github.com/google/uuid"
)

type OAuthClientPublicID struct {
	value uuid.UUID
}

func NewOAuthClientPublicID(value uuid.UUID) OAuthClientPublicID {
	return OAuthClientPublicID{value: value}
}

func (id OAuthClientPublicID) Value() uuid.UUID {
	return id.value
}

func (id OAuthClientPublicID) String() string {
	return id.value.String()
}

func ParseOAuthClientPublicID(s string) (OAuthClientPublicID, error) {
	uuid, err := uuid.Parse(s)
	if err != nil {
		return OAuthClientPublicID{}, err
	}
	return NewOAuthClientPublicID(uuid), nil
}
