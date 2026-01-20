package pool

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type ProviderAttributeName string

type AttributeMapping struct {
	AttributeID      attr.AttributeID
	ProviderAttrName ProviderAttributeName
}
