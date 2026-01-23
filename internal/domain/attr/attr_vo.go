package attr

import (
	"errors"
	"slices"
)

type AttributeInternalID string

func (i AttributeInternalID) String() string {
	return string(i)
}

type AttributeID string

func (a AttributeID) String() string {
	return string(a)
}

type AttributeName string

func (a AttributeName) String() string {
	return string(a)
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
