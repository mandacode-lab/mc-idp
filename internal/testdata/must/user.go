package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

// UserInternalID creates a user.UserInternalID from an int64, failing the test if invalid.
func UserInternalID(t *testing.T, value int64) user.UserInternalID {
	t.Helper()
	id, err := user.NewUserInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Subject creates a user.Subject from a string, failing the test if invalid.
func Subject(t *testing.T, value string) user.Subject {
	t.Helper()
	subject, err := user.NewSubject(value)
	if err != nil {
		t.Fatal(err)
	}
	return subject
}

// ProviderUID creates a user.ProviderUID from a string, failing the test if invalid.
func ProviderUID(t *testing.T, value string) user.ProviderUID {
	t.Helper()
	uid, err := user.NewProviderUID(value)
	if err != nil {
		t.Fatal(err)
	}
	return uid
}
