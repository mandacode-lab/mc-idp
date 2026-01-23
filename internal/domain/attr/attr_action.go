package attr

import (
	"fmt"
	"strconv"
	"time"
)

func (a *Attribute) UpdateName(newName AttributeName) {
	a.name = newName
	a.updatedAt = time.Now()
}

func (a *Attribute) UpdateDataType(newDataType AttributeDataType) {
	a.dataType = newDataType
	a.updatedAt = time.Now()
}

func (a *Attribute) UpdateSystem(newSystem bool) {
	a.system = newSystem
	a.updatedAt = time.Now()
}

// ValidateAndConvertValue validates if the given value matches the attribute's data type
// and converts it to string suitable for storage as AttributeValue.
// Returns an error if the value type doesn't match the expected data type.
func (a *Attribute) ValidateAndConvertValue(value any) (string, error) {
	switch a.dataType {
	case AttributeDataTypeString:
		return fmt.Sprintf("%v", value), nil

	case AttributeDataTypeInt:
		strVal := fmt.Sprintf("%v", value)
		if _, err := strconv.ParseInt(strVal, 10, 64); err != nil {
			return "", fmt.Errorf("attribute %s expects int but got invalid value: %s", a.id, strVal)
		}
		return strVal, nil

	case AttributeDataTypeFloat:
		strVal := fmt.Sprintf("%v", value)
		if _, err := strconv.ParseFloat(strVal, 64); err != nil {
			return "", fmt.Errorf("attribute %s expects float but got invalid value: %s", a.id, strVal)
		}
		return strVal, nil

	case AttributeDataTypeBoolean:
		strVal := fmt.Sprintf("%v", value)
		if _, err := strconv.ParseBool(strVal); err != nil {
			return "", fmt.Errorf("attribute %s expects boolean but got invalid value: %s", a.id, strVal)
		}
		return strVal, nil

	default:
		return "", fmt.Errorf("attribute %s has unsupported data type: %s", a.id, a.dataType)
	}
}
