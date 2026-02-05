package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
)

// TokenPolicyInternalID creates a tokenpolicy.TokenPolicyInternalID from an int, failing the test if invalid.
func TokenPolicyInternalID(t *testing.T, value int) tokenpolicy.TokenPolicyInternalID {
	t.Helper()
	id, err := tokenpolicy.NewTokenPolicyInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TokenPolicyID creates a tokenpolicy.TokenPolicyID from a string, failing the test if invalid.
func TokenPolicyID(t *testing.T, value string) tokenpolicy.TokenPolicyID {
	t.Helper()
	id, err := tokenpolicy.NewTokenPolicyID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TokenPolicyName creates a tokenpolicy.TokenPolicyName from a string, failing the test if invalid.
func TokenPolicyName(t *testing.T, value string) tokenpolicy.TokenPolicyName {
	t.Helper()
	name, err := tokenpolicy.NewTokenPolicyName(value)
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// TokenType creates a tokenpolicy.TokenType from a string, failing the test if invalid.
func TokenType(t *testing.T, value string) tokenpolicy.TokenType {
	t.Helper()
	tt, err := tokenpolicy.NewTokenType(value)
	if err != nil {
		t.Fatal(err)
	}
	return tt
}

// TokenPolicyAudience creates a tokenpolicy.Audience from a string, failing the test if invalid.
func TokenPolicyAudience(t *testing.T, value string) tokenpolicy.Audience {
	t.Helper()
	audience, err := tokenpolicy.NewAudience(value)
	if err != nil {
		t.Fatal(err)
	}
	return audience
}
