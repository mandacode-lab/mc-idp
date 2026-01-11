package attr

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

func (a AttributeDataType) Values() []string {
	return []string{
		string(AttributeDataTypeString),
		string(AttributeDataTypeNumber),
		string(AttributeDataTypeBoolean),
	}
}
