package profile

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type Profile struct {
	id            *ProfileInternalID
	userID        user.UserInternalID
	username      Username
	email         *Email
	emailVerified bool
	nickname      *Nickname
	fullName      *FullName
	bio           *Bio
	avatarURL     *AvatarURL
	createdAt     time.Time
	updatedAt     time.Time
}

func NewProfile(
	id *ProfileInternalID,
	userID user.UserInternalID,
	username Username,
	email *Email,
	emailVerified bool,
	nickname *Nickname,
	fullName *FullName,
	bio *Bio,
	avatarURL *AvatarURL,
	createdAt time.Time,
	updatedAt time.Time,
) *Profile {
	return &Profile{
		id:            id,
		userID:        userID,
		username:      username,
		email:         email,
		emailVerified: emailVerified,
		nickname:      nickname,
		fullName:      fullName,
		bio:           bio,
		avatarURL:     avatarURL,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

// Getters
func (p *Profile) ID() *ProfileInternalID      { return p.id }
func (p *Profile) UserID() user.UserInternalID { return p.userID }
func (p *Profile) Username() Username          { return p.username }
func (p *Profile) Email() *Email               { return p.email }
func (p *Profile) EmailVerified() bool         { return p.emailVerified }
func (p *Profile) Nickname() *Nickname         { return p.nickname }
func (p *Profile) FullName() *FullName         { return p.fullName }
func (p *Profile) Bio() *Bio                   { return p.bio }
func (p *Profile) AvatarURL() *AvatarURL       { return p.avatarURL }
func (p *Profile) CreatedAt() time.Time        { return p.createdAt }
func (p *Profile) UpdatedAt() time.Time        { return p.updatedAt }

type ProfileInternalID int64

func (i ProfileInternalID) Int64() int64 {
	return int64(i)
}

func NewProfileInternalID(value int64) (ProfileInternalID, error) {
	if value <= 0 {
		return 0, errors.New("profile internal ID must be positive")
	}
	return ProfileInternalID(value), nil
}

type Username string

func NewUsername(name string) (Username, error) {
	if name == "" {
		return "", errors.New("username cannot be empty")
	}
	return Username(name), nil
}

type Email string

func NewEmail(email string) (Email, error) {
	if email == "" {
		return "", errors.New("email cannot be empty")
	}
	return Email(email), nil
}

type Nickname string

func NewNickname(name string) (Nickname, error) {
	if name == "" {
		return "", errors.New("nickname cannot be empty")
	}
	return Nickname(name), nil
}

type FullName string

func NewFullName(name string) (FullName, error) {
	if name == "" {
		return "", errors.New("full name cannot be empty")
	}
	return FullName(name), nil
}

type Bio string

func NewBio(bio string) (Bio, error) {
	if bio == "" {
		return "", errors.New("bio cannot be empty")
	}
	return Bio(bio), nil
}

type AvatarURL string

func NewAvatarURL(url string) (AvatarURL, error) {
	if url == "" {
		return "", errors.New("avatar URL cannot be empty")
	}
	return AvatarURL(url), nil
}
