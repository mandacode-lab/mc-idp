package attr

import (
	"errors"
	"slices"
)

type AttributeID string

type AttributeName string

type AttributeDataType string

const (
	AttributeDataTypeString  AttributeDataType = "STRING"
	AttributeDataTypeNumber  AttributeDataType = "NUMBER"
	AttributeDataTypeBoolean AttributeDataType = "BOOLEAN"
)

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
