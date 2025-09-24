package value

import "errors"

var ErrInvalidOAuthClientID = errors.New("invalid oauth client ID")

type OAuthClientID struct {
	value string
}

func NewOAuthClientID(value string) OAuthClientID {
	return OAuthClientID{value: value}
}

func ParseOAuthClientID(value string) (OAuthClientID, error) {
	if value == "" {
		return OAuthClientID{}, ErrInvalidOAuthClientID
	}
	return OAuthClientID{value: value}, nil
}

func (ocid OAuthClientID) Value() string {
	return ocid.value
}

func (ocid OAuthClientID) String() string {
	return ocid.value
}
