package user

import "time"

func (u *UserInfo) UpdateNickname(nickname Nickname) {
	u.nickname = nickname
	u.updatedAt = time.Now()
}

func (u *UserInfo) UpdateEmail(email Email) {
	u.email = email
	u.updatedAt = time.Now()
}

func (u *UserInfo) UpdateRawData(rawData []byte) {
	u.rawData = rawData
	u.updatedAt = time.Now()
}
