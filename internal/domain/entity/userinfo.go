package entity

import (
	"time"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserInfo struct {
	id        vo.UserInfoID
	nickname  string
	email     string
	rawData   []byte
	createdAt time.Time
	updatedAt time.Time
}

func NewUserInfo(
	id vo.UserInfoID,
	nickname string,
	email string,
	rawData []byte,
	createdAt time.Time,
	updatedAt time.Time,
) *UserInfo {
	return &UserInfo{
		id:        id,
		nickname:  nickname,
		email:     email,
		rawData:   rawData,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func DraftUserInfo(
	nickname string,
	email string,
	rawData []byte,
) *UserInfo {
	now := time.Now().UTC()
	id := vo.NewUserInfoID(0) // ID will be set by the database

	ui := NewUserInfo(
		id,
		nickname,
		email,
		rawData,
		now,
		now,
	)

	return ui
}

// Getter methods

func (ui *UserInfo) ID() vo.UserInfoID {
	return ui.id
}

func (ui *UserInfo) Nickname() string {
	return ui.nickname
}

func (ui *UserInfo) Email() string {
	return ui.email
}

func (ui *UserInfo) RawData() []byte {
	return ui.rawData
}

func (ui *UserInfo) CreatedAt() time.Time {
	return ui.createdAt
}

func (ui *UserInfo) UpdatedAt() time.Time {
	return ui.updatedAt
}

// Update methods

func (ui *UserInfo) UpdateNickname(nickname string) {
	ui.nickname = nickname
	ui.updatedAt = time.Now().UTC()
}

func (ui *UserInfo) UpdateEmail(email string) {
	ui.email = email
	ui.updatedAt = time.Now().UTC()
}

func (ui *UserInfo) UpdateRawData(rawData []byte) {
	ui.rawData = rawData
	ui.updatedAt = time.Now().UTC()
}
