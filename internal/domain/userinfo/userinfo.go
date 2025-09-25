package userinfo

import (
	"time"

	"github.com/google/uuid"
	userinfoval "github.com/mandacode-com/mandacode-idp/internal/domain/userinfo/value"
)

type UserInfo struct {
	id        userinfoval.ID
	publicID  userinfoval.PublicID
	nickname  string
	email     string
	rawData   []byte
	createdAt time.Time
	updatedAt time.Time
}

func NewUserInfo(
	id userinfoval.ID,
	publicID userinfoval.PublicID,
	nickname string,
	email string,
	rawData []byte,
	createdAt time.Time,
	updatedAt time.Time,
) *UserInfo {
	return &UserInfo{
		id:        id,
		publicID:  publicID,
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
	id := userinfoval.NewID(0) // ID will be set by the database
	publicID := userinfoval.NewPublicID(uuid.New())

	ui := NewUserInfo(
		id,
		publicID,
		nickname,
		email,
		rawData,
		now,
		now,
	)

	return ui
}

// Getter methods

func (ui *UserInfo) ID() userinfoval.ID {
	return ui.id
}

func (ui *UserInfo) PublicID() userinfoval.PublicID {
	return ui.publicID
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


