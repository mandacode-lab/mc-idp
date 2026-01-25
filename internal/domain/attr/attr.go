package attr

import (
	"errors"
	"slices"
	"time"
)

type AttributeInternalID string

func (i AttributeInternalID) String() string {
	return string(i)
}

func NewAttributeInternalID(value string) (AttributeInternalID, error) {
	if value == "" {
		return "", errors.New("attribute internal ID cannot be empty")
	}
	return AttributeInternalID(value), nil
}

type AttributeID string

func (a AttributeID) String() string {
	return string(a)
}

func NewAttributeID(value string) (AttributeID, error) {
	if value == "" {
		return "", errors.New("attribute ID cannot be empty")
	}
	return AttributeID(value), nil
}

type AttributeName string

func (a AttributeName) String() string {
	return string(a)
}

func NewAttributeName(value string) (AttributeName, error) {
	if value == "" {
		return "", errors.New("attribute name cannot be empty")
	}
	return AttributeName(value), nil
}

type AttributeDataType string

const (
	AttributeDataTypeString  AttributeDataType = "STRING"
	AttributeDataTypeInt     AttributeDataType = "INT"
	AttributeDataTypeFloat   AttributeDataType = "FLOAT"
	AttributeDataTypeBoolean AttributeDataType = "BOOLEAN"
)

func (a AttributeDataType) Values() []string {
	return []string{
		string(AttributeDataTypeString),
		string(AttributeDataTypeInt),
		string(AttributeDataTypeFloat),
		string(AttributeDataTypeBoolean),
	}
}

func (a AttributeDataType) Validate() error {
	if !slices.Contains(a.Values(), string(a)) {
		return errors.New("invalid attribute data type")
	}
	return nil
}

func (a AttributeDataType) String() string {
	return string(a)
}

func NewAttributeDataType(value string) (AttributeDataType, error) {
	if value == "" {
		return "", errors.New("attribute data type cannot be empty")
	}
	dataType := AttributeDataType(value)
	if err := dataType.Validate(); err != nil {
		return "", err
	}
	return dataType, nil
}

type Attribute struct {
	id          AttributeInternalID
	attributeID AttributeID
	name        AttributeName
	dataType    AttributeDataType
	system      bool
	createdAt   time.Time
	updatedAt   time.Time
}

func NewAttribute(
	internalID AttributeInternalID,
	attributeID AttributeID,
	name AttributeName,
	dataType AttributeDataType,
	system bool,
	createdAt time.Time,
	updatedAt time.Time,
) *Attribute {
	return &Attribute{
		id:          internalID,
		attributeID: attributeID,
		name:        name,
		dataType:    dataType,
		system:      system,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (a *Attribute) InternalID() AttributeInternalID { return a.id }
func (a *Attribute) AttributeID() AttributeID        { return a.attributeID }
func (a *Attribute) Name() AttributeName             { return a.name }
func (a *Attribute) DataType() AttributeDataType     { return a.dataType }
func (a *Attribute) System() bool                    { return a.system }
func (a *Attribute) CreatedAt() time.Time            { return a.createdAt }
func (a *Attribute) UpdatedAt() time.Time            { return a.updatedAt }
