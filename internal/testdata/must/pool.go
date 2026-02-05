package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
)

// PoolInternalID creates a pool.PoolInternalID from an int, failing the test if invalid.
func PoolInternalID(t *testing.T, value int) pool.PoolInternalID {
	t.Helper()
	id, err := pool.NewPoolInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// PoolID creates a pool.PoolID from a string, failing the test if invalid.
func PoolID(t *testing.T, value string) pool.PoolID {
	t.Helper()
	id, err := pool.NewPoolID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// PoolName creates a pool.PoolName from a string, failing the test if invalid.
func PoolName(t *testing.T, value string) pool.PoolName {
	t.Helper()
	name, err := pool.NewPoolName(value)
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// PoolDescription creates a pool.PoolDescription from a string, failing the test if invalid.
func PoolDescription(t *testing.T, value string) pool.PoolDescription {
	t.Helper()
	desc, err := pool.NewPoolDescription(value)
	if err != nil {
		t.Fatal(err)
	}
	return desc
}

// Issuer creates a pool.Issuer from a string, failing the test if invalid.
func Issuer(t *testing.T, value string) pool.Issuer {
	t.Helper()
	issuer, err := pool.NewIssuer(value)
	if err != nil {
		t.Fatal(err)
	}
	return issuer
}
