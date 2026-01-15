package user

type AttributeValue []byte

func NewAttributeValue(value []byte) AttributeValue {
	return AttributeValue(value)
}

func (a AttributeValue) Bytes() []byte {
	return []byte(a)
}

func (a AttributeValue) String() string {
	return string(a)
}
