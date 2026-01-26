package profile

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type Profile struct {
	internalID    ProfileInternalID
	userID        user.UserInternalID
	username      Username
	email         *Email
	emailVerified bool
	nickname      *Nickname
	fullName      *FullName
	bio           *Bio
	avatarURL     *AvatarURL
	customAttrs   map[CustomAttributeKey]CustomAttributeValue
	createdAt     time.Time
	updatedAt     time.Time
}

func NewProfile(
	internalID ProfileInternalID,
	userID user.UserInternalID,
	username Username,
	email *Email,
	emailVerified bool,
	nickname *Nickname,
	fullName *FullName,
	bio *Bio,
	avatarURL *AvatarURL,
	customAttrs map[CustomAttributeKey]CustomAttributeValue,
	createdAt time.Time,
	updatedAt time.Time,
) *Profile {
	return &Profile{
		internalID:    internalID,
		userID:        userID,
		username:      username,
		email:         email,
		emailVerified: emailVerified,
		nickname:      nickname,
		fullName:      fullName,
		bio:           bio,
		avatarURL:     avatarURL,
		customAttrs:   customAttrs,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

// Getters
func (p *Profile) InternalID() ProfileInternalID { return p.internalID }
func (p *Profile) UserID() user.UserInternalID   { return p.userID }
func (p *Profile) Username() Username            { return p.username }
func (p *Profile) Email() *Email                 { return p.email }
func (p *Profile) EmailVerified() bool           { return p.emailVerified }
func (p *Profile) Nickname() *Nickname           { return p.nickname }
func (p *Profile) FullName() *FullName           { return p.fullName }
func (p *Profile) Bio() *Bio                     { return p.bio }
func (p *Profile) AvatarURL() *AvatarURL         { return p.avatarURL }
func (p *Profile) CustomAttributes() map[CustomAttributeKey]CustomAttributeValue {
	return p.customAttrs
}
func (p *Profile) CreatedAt() time.Time { return p.createdAt }
func (p *Profile) UpdatedAt() time.Time { return p.updatedAt }

type ProfileInternalID int64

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

type CustomAttributeKey string

func NewCustomAttributeKey(key string) (CustomAttributeKey, error) {
	if key == "" {
		return "", errors.New("custom attribute key cannot be empty")
	}
	return CustomAttributeKey(key), nil
}

type CustomAttributeValue string

func NewCustomAttributeValue(value string) (CustomAttributeValue, error) {
	if value == "" {
		return "", errors.New("custom attribute value cannot be empty")
	}
	return CustomAttributeValue(value), nil
}
