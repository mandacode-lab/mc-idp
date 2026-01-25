package attr

import (
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

// toDomain converts an ent.Attribute to a domain attr.Attribute.
func toDomain(e *ent.Attribute) (*attr.Attribute, error) {
	if e == nil {
		return nil, errors.New("attribute entity is nil")
	}

	internalID, err := attr.NewAttributeInternalID(e.ID)
	if err != nil {
		return nil, err
	}

	attributeID, err := attr.NewAttributeID(e.AttributeID)
	if err != nil {
		return nil, err
	}

	name, err := attr.NewAttributeName(e.Name)
	if err != nil {
		return nil, err
	}

	dataType, err := attr.NewAttributeDataType(e.DataType.String())
	if err != nil {
		return nil, err
	}

	return attr.NewAttribute(
		internalID,
		attributeID,
		name,
		dataType,
		e.System,
		e.CreatedAt,
		e.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.Attribute to domain attributes.
func toDomainList(entities []*ent.Attribute) ([]*attr.Attribute, error) {
	result := make([]*attr.Attribute, len(entities))
	for i, e := range entities {
		a, err := toDomain(e)
		if err != nil {
			return nil, err
		}
		result[i] = a
	}
	return result, nil
}
