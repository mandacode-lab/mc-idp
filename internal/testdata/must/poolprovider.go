package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/poolprovider"
)

// ClaimKey creates a poolprovider.ClaimKey from a string, failing the test if invalid.
func ClaimKey(t *testing.T, value string) poolprovider.ClaimKey {
	t.Helper()
	key, err := poolprovider.NewClaimKey(value)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// ClaimTarget creates a poolprovider.ClaimTarget from a string, failing the test if invalid.
func ClaimTarget(t *testing.T, value string) poolprovider.ClaimTarget {
	t.Helper()
	target, err := poolprovider.NewClaimTarget(value)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

// ClaimFormat creates a poolprovider.ClaimFormat from a string, failing the test if invalid.
func ClaimFormat(t *testing.T, value string) poolprovider.ClaimFormat {
	t.Helper()
	format, err := poolprovider.NewClaimFormat(value)
	if err != nil {
		t.Fatal(err)
	}
	return format
}
