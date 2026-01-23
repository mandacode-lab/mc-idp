package attr

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

// toDomain converts an ent.Attribute to a domain attr.Attribute.
func toDomain(e *ent.Attribute) *attr.Attribute {
	if e == nil {
		return nil
	}

	return attr.NewAttribute(
		attr.AttributeInternalID(e.ID),
		attr.AttributeID(e.AttributeID),
		attr.AttributeName(e.Name),
		e.DataType,
		e.System,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.Attribute to domain attributes.
func toDomainList(entities []*ent.Attribute) []*attr.Attribute {
	result := make([]*attr.Attribute, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
