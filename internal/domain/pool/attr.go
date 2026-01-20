package pool

import "github.com/mandacode-com/mandacode-idp/internal/domain/attr"

type PoolAttribute struct {
	AttributeID attr.AttributeID
	Required    bool
	Mutable     bool
}
