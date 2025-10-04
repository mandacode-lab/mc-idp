package entity

import (
	"time"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserInfo struct {
	id        vo.UserInfoID
	userID    vo.UserID
	nickname  string
	email     string
	rawData   []byte
	createdAt time.Time
	updatedAt time.Time
}

func NewUserInfo(
	id vo.UserInfoID,
	userID vo.UserID,
	nickname string,
	email string,
	rawData []byte,
	createdAt time.Time,
	updatedAt time.Time,
) *UserInfo {
	return &UserInfo{
		id:        id,
		userID:    userID,
		nickname:  nickname,
		email:     email,
		rawData:   rawData,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func DraftUserInfo(
	userID vo.UserID,
	nickname string,
	email string,
	rawData []byte,
) *UserInfo {
	now := time.Now().UTC()
	// UserInfo uses same ID as User for one-to-one relationship
	id := vo.NewUserInfoID(userID.Value())

	// Fallback nickname logic: use email prefix if nickname is empty
	if nickname == "" && email != "" {
		if atIdx := findChar(email, '@'); atIdx > 0 {
			nickname = email[:atIdx]
		}
	}
	// If still empty, use default
	if nickname == "" {
		nickname = "User"
	}

	ui := NewUserInfo(
		id,
		userID,
		nickname,
		email,
		rawData,
		now,
		now,
	)

	return ui
}

func findChar(s string, c rune) int {
	for i, ch := range s {
		if ch == c {
			return i
		}
	}
	return -1
}

// Getter methods

func (ui *UserInfo) ID() vo.UserInfoID {
	return ui.id
}

func (ui *UserInfo) UserID() vo.UserID {
	return ui.userID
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
