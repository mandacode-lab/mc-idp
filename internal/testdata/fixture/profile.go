package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/profile"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

var (
	DefaultTestProfileInternalID profile.ProfileInternalID
	DefaultTestUserID           user.UserInternalID
	DefaultTestUsername         profile.Username
	DefaultTestEmail            profile.Email
	DefaultTestNickname         profile.Nickname
	DefaultTestFullName         profile.FullName
	DefaultTestBio              profile.Bio
	DefaultTestAvatarURL        profile.AvatarURL
)

func init() {
	var err error
	DefaultTestProfileInternalID, err = profile.NewProfileInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestUserID, err = user.NewUserInternalID(123)
	if err != nil {
		panic(err)
	}
	DefaultTestUsername, err = profile.NewUsername("testuser")
	if err != nil {
		panic(err)
	}
	DefaultTestEmail, err = profile.NewEmail("test@example.com")
	if err != nil {
		panic(err)
	}
	DefaultTestNickname, err = profile.NewNickname("Test User")
	if err != nil {
		panic(err)
	}
	DefaultTestFullName, err = profile.NewFullName("Test User Full Name")
	if err != nil {
		panic(err)
	}
	DefaultTestBio, err = profile.NewBio("Test bio")
	if err != nil {
		panic(err)
	}
	DefaultTestAvatarURL, err = profile.NewAvatarURL("https://example.com/avatar.jpg")
	if err != nil {
		panic(err)
	}
}

type ProfileOption func(*profileBuilder)

type profileBuilder struct {
	id            *profile.ProfileInternalID
	userID        user.UserInternalID
	username      profile.Username
	email         *profile.Email
	emailVerified bool
	nickname      *profile.Nickname
	fullName      *profile.FullName
	bio           *profile.Bio
	avatarURL     *profile.AvatarURL
	createdAt     time.Time
	updatedAt     time.Time
}

func Profile(opts ...ProfileOption) *profile.Profile {
	builder := &profileBuilder{
		id:            &DefaultTestProfileInternalID,
		userID:        DefaultTestUserID,
		username:      DefaultTestUsername,
		email:         &DefaultTestEmail,
		emailVerified: true,
		nickname:      &DefaultTestNickname,
		fullName:      &DefaultTestFullName,
		bio:           &DefaultTestBio,
		avatarURL:     &DefaultTestAvatarURL,
		createdAt:     fixedTime,
		updatedAt:     fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return profile.NewProfile(
		builder.id,
		builder.userID,
		builder.username,
		builder.email,
		builder.emailVerified,
		builder.nickname,
		builder.fullName,
		builder.bio,
		builder.avatarURL,
		builder.createdAt,
		builder.updatedAt,
	)
}

// Profile Options

func WithProfileInternalID(id profile.ProfileInternalID) ProfileOption {
	return func(b *profileBuilder) {
		b.id = &id
	}
}

func WithNoProfileInternalID() ProfileOption {
	return func(b *profileBuilder) {
		b.id = nil
	}
}

func WithProfileUserID(userID user.UserInternalID) ProfileOption {
	return func(b *profileBuilder) {
		b.userID = userID
	}
}

func WithProfileUsername(username profile.Username) ProfileOption {
	return func(b *profileBuilder) {
		b.username = username
	}
}

func WithProfileEmail(email profile.Email) ProfileOption {
	return func(b *profileBuilder) {
		b.email = &email
	}
}

func WithNoProfileEmail() ProfileOption {
	return func(b *profileBuilder) {
		b.email = nil
	}
}

func WithProfileEmailVerified(verified bool) ProfileOption {
	return func(b *profileBuilder) {
		b.emailVerified = verified
	}
}

func WithProfileNickname(nickname profile.Nickname) ProfileOption {
	return func(b *profileBuilder) {
		b.nickname = &nickname
	}
}

func WithNoProfileNickname() ProfileOption {
	return func(b *profileBuilder) {
		b.nickname = nil
	}
}

func WithProfileFullName(fullName profile.FullName) ProfileOption {
	return func(b *profileBuilder) {
		b.fullName = &fullName
	}
}

func WithNoProfileFullName() ProfileOption {
	return func(b *profileBuilder) {
		b.fullName = nil
	}
}

func WithProfileBio(bio profile.Bio) ProfileOption {
	return func(b *profileBuilder) {
		b.bio = &bio
	}
}

func WithNoProfileBio() ProfileOption {
	return func(b *profileBuilder) {
		b.bio = nil
	}
}

func WithProfileAvatarURL(avatarURL profile.AvatarURL) ProfileOption {
	return func(b *profileBuilder) {
		b.avatarURL = &avatarURL
	}
}

func WithNoProfileAvatarURL() ProfileOption {
	return func(b *profileBuilder) {
		b.avatarURL = nil
	}
}

func WithProfileCreatedAt(createdAt time.Time) ProfileOption {
	return func(b *profileBuilder) {
		b.createdAt = createdAt
	}
}

func WithProfileUpdatedAt(updatedAt time.Time) ProfileOption {
	return func(b *profileBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithProfileTimestamps(createdAt, updatedAt time.Time) ProfileOption {
	return func(b *profileBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}
