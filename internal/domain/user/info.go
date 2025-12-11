package user

import "time"

type UserInfo struct {
	nickname  Nickname
	email     Email
	rawData   []byte
	createdAt time.Time
	updatedAt time.Time
}

func NewUserInfo(
	nickname Nickname,
	email Email,
	rawData []byte,
	createdAt time.Time,
	updatedAt time.Time,
) *UserInfo {
	return &UserInfo{
		nickname:  nickname,
		email:     email,
		rawData:   rawData,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (ui *UserInfo) Nickname() Nickname   { return ui.nickname }
func (ui *UserInfo) Email() Email         { return ui.email }
func (ui *UserInfo) RawData() []byte      { return ui.rawData }
func (ui *UserInfo) CreatedAt() time.Time { return ui.createdAt }
func (ui *UserInfo) UpdatedAt() time.Time { return ui.updatedAt }
