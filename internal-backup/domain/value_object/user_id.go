package vo

import (
	"strconv"
)

type UserID struct {
	value int64
}

func NewUserID(value int64) UserID {
	return UserID{value: value}
}

func (id UserID) Value() int64 {
	return id.value
}

func (id UserID) String() string {
	return strconv.FormatInt(id.value, 10)
}
