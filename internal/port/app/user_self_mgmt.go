package app

import "time"

type SelfGetUserInput struct {
	AccessToken string
}

type SelfGetUserResult struct {
	UserID    string
	ServiceID string
	Provider  string
	Nickname  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SelfUpdateUserInput struct {
	AccessToken string
	Nickname    *string
	Email       *string
}

type SelfDeleteUserInput struct {
	AccessToken string
}

type UserSelfManagement interface {
	Get(input *SelfGetUserInput) (*SelfGetUserResult, error)
	Update(input *SelfUpdateUserInput) error
	Delete(input *SelfDeleteUserInput) error
}
