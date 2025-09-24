package value

import "errors"

var ErrInvalidProviderID = errors.New("invalid provider ID")

type ProviderID struct {
	value string
}

func NewProviderID(value string) ProviderID {
	return ProviderID{value: value}
}

func ParseProviderID(value string) (ProviderID, error) {
	if value == "" {
		return ProviderID{}, ErrInvalidProviderID
	}
	return ProviderID{value: value}, nil
}

func (pid ProviderID) Value() string {
	return pid.value
}

func (pid ProviderID) String() string {
	return pid.value
}
