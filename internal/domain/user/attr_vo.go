package user

type AttributeValue []byte

func (a AttributeValue) Bytes() []byte {
	return []byte(a)
}

func (a AttributeValue) String() string {
	return string(a)
}
