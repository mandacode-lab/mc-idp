package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/profile"
)

// ProfileInternalID creates a profile.ProfileInternalID from an int64, failing the test if invalid.
func ProfileInternalID(t *testing.T, value int64) profile.ProfileInternalID {
	t.Helper()
	id, err := profile.NewProfileInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Username creates a profile.Username from a string, failing the test if invalid.
func Username(t *testing.T, value string) profile.Username {
	t.Helper()
	username, err := profile.NewUsername(value)
	if err != nil {
		t.Fatal(err)
	}
	return username
}

// Email creates a profile.Email from a string, failing the test if invalid.
func Email(t *testing.T, value string) profile.Email {
	t.Helper()
	email, err := profile.NewEmail(value)
	if err != nil {
		t.Fatal(err)
	}
	return email
}

// Nickname creates a profile.Nickname from a string, failing the test if invalid.
func Nickname(t *testing.T, value string) profile.Nickname {
	t.Helper()
	nickname, err := profile.NewNickname(value)
	if err != nil {
		t.Fatal(err)
	}
	return nickname
}

// FullName creates a profile.FullName from a string, failing the test if invalid.
func FullName(t *testing.T, value string) profile.FullName {
	t.Helper()
	fullName, err := profile.NewFullName(value)
	if err != nil {
		t.Fatal(err)
	}
	return fullName
}

// Bio creates a profile.Bio from a string, failing the test if invalid.
func Bio(t *testing.T, value string) profile.Bio {
	t.Helper()
	bio, err := profile.NewBio(value)
	if err != nil {
		t.Fatal(err)
	}
	return bio
}

// AvatarURL creates a profile.AvatarURL from a string, failing the test if invalid.
func AvatarURL(t *testing.T, value string) profile.AvatarURL {
	t.Helper()
	url, err := profile.NewAvatarURL(value)
	if err != nil {
		t.Fatal(err)
	}
	return url
}
