package vo

import (
	"strconv"
)

type UserInfoID struct {
	value int64
}

func NewUserInfoID(value int64) UserInfoID {
	return UserInfoID{value: value}
}

func (id UserInfoID) Value() int64 {
	return id.value
}

func (id UserInfoID) String() string {
	return strconv.FormatInt(id.value, 10)
}
