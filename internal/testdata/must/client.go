package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
)

// ClientInternalID creates a client.ClientInternalID from an int64, failing the test if invalid.
func ClientInternalID(t *testing.T, value int64) client.ClientInternalID {
	t.Helper()
	id, err := client.NewClientInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// ClientID creates a client.ClientID from a string, failing the test if invalid.
func ClientID(t *testing.T, value string) client.ClientID {
	t.Helper()
	id, err := client.NewClientID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// ClientName creates a client.ClientName from a string, failing the test if invalid.
func ClientName(t *testing.T, value string) client.ClientName {
	t.Helper()
	name, err := client.NewClientName(value)
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// EncryptedSecret creates a client.EncryptedSecret from bytes, failing the test if invalid.
func EncryptedSecret(t *testing.T, value []byte) client.EncryptedSecret {
	t.Helper()
	secret, err := client.NewEncryptedSecret(value)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// Audience creates a client.Audience from a string, failing the test if invalid.
func Audience(t *testing.T, value string) client.Audience {
	t.Helper()
	audience, err := client.NewAudience(value)
	if err != nil {
		t.Fatal(err)
	}
	return audience
}
