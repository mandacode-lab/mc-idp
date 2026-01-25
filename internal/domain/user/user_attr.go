package user

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type UserAttribute struct {
	attributeID attr.AttributeInternalID
	value       AttributeValue
	createdAt   time.Time
	updatedAt   time.Time
}

func NewUserAttribute(
	attributeID attr.AttributeInternalID,
	value AttributeValue,
	createdAt time.Time,
	updatedAt time.Time,
) UserAttribute {
	return UserAttribute{
		attributeID: attributeID,
		value:       value,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// Getters
func (ua UserAttribute) AttributeID() attr.AttributeInternalID { return ua.attributeID }
func (ua UserAttribute) Value() AttributeValue                 { return ua.value }
func (ua UserAttribute) CreatedAt() time.Time                  { return ua.createdAt }
func (ua UserAttribute) UpdatedAt() time.Time                  { return ua.updatedAt }

type AttributeValue string

func (av AttributeValue) String() string {
	return string(av)
}

func NewAttributeValue(value string) (AttributeValue, error) {
	if value == "" {
		return "", errors.New("attribute value cannot be empty")
	}
	return AttributeValue(value), nil
}
