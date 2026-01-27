package cast

import (
	castport "github.com/mandacode-com/mandacode-idp/internal/port/cast"
	"github.com/spf13/cast"
)

// castAdapter implements castport.CastComponent
type castAdapter struct{}

func NewCastComponent() castport.Cast {
	return &castAdapter{}
}

func (c *castAdapter) ToString(value any) (string, error) {
	result, err := cast.ToStringE(value)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (c *castAdapter) ToInt(value any) (int64, error) {
	result, err := cast.ToInt64E(value)
	if err != nil {
		return 0, err
	}
	return result, nil
}

func (c *castAdapter) ToBool(value any) (bool, error) {
	result, err := cast.ToBoolE(value)
	if err != nil {
		return false, err
	}
	return result, nil
}
