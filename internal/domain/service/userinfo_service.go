package service

import (
	"bytes"

	"github.com/mandacode-com/mandacode-idp/internal/domain/userinfo"
)

// UserInfoService contains pure business logic related to UserInfo domain
type UserInfoService struct{}

func NewUserInfoService() *UserInfoService {
	return &UserInfoService{}
}

// DetectChanges compares current UserInfo with new OAuth data and returns what changed
func (s *UserInfoService) DetectChanges(
	currentInfo *userinfo.UserInfo,
	newNickname string,
	newEmail string,
	newRawData []byte,
) *UserInfoChanges {
	return &UserInfoChanges{
		NicknameChanged: currentInfo.Nickname() != newNickname,
		EmailChanged:    currentInfo.Email() != newEmail,
		RawDataChanged:  !bytes.Equal(currentInfo.RawData(), newRawData),
	}
}

// ShouldUpdateUserInfo determines if UserInfo should be updated based on business rules
func (s *UserInfoService) ShouldUpdateUserInfo(changes *UserInfoChanges) bool {
	return changes.NicknameChanged || changes.EmailChanged || changes.RawDataChanged
}

// ApplyChanges applies the detected changes to UserInfo entity
func (s *UserInfoService) ApplyChanges(
	userInfo *userinfo.UserInfo,
	changes *UserInfoChanges,
	newNickname string,
	newEmail string,
	newRawData []byte,
) error {
	if !s.ShouldUpdateUserInfo(changes) {
		return ErrNoChanges
	}

	if changes.NicknameChanged {
		userInfo.UpdateNickname(newNickname)
	}
	if changes.EmailChanged {
		userInfo.UpdateEmail(newEmail)
	}
	if changes.RawDataChanged {
		userInfo.UpdateRawData(newRawData)
	}

	return nil
}

// UserInfoChanges represents what has changed in UserInfo
type UserInfoChanges struct {
	NicknameChanged bool
	EmailChanged    bool
	RawDataChanged  bool
}
