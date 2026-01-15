package attr

import (
	"errors"
	"slices"
)

type AttributeID string

func NewAttributeID(id string) AttributeID {
	return AttributeID(id)
}

type AttributeName string

func NewAttributeName(name string) AttributeName {
	return AttributeName(name)
}

type AttributeDataType string

const (
	AttributeDataTypeString  AttributeDataType = "STRING"
	AttributeDataTypeNumber  AttributeDataType = "NUMBER"
	AttributeDataTypeBoolean AttributeDataType = "BOOLEAN"
)

func NewAttributeDataType(dataType string) (AttributeDataType, error) {
	a := AttributeDataType(dataType)
	if err := a.Validate(); err != nil {
		return "", err
	}
	return a, nil
}

func (a AttributeDataType) Values() []string {
	return []string{
		string(AttributeDataTypeString),
		string(AttributeDataTypeNumber),
		string(AttributeDataTypeBoolean),
	}
}

func (a AttributeDataType) Validate() error {
	if !slices.Contains(a.Values(), string(a)) {
		return errors.New("invalid attribute data type")
	}
	return nil
}
