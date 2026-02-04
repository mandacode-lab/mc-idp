package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

// ProviderInternalID creates a provider.ProviderInternalID from an int, failing the test if invalid.
func ProviderInternalID(t *testing.T, value int) provider.ProviderInternalID {
	t.Helper()
	id, err := provider.NewProviderInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// ProviderID creates a provider.ProviderID from a string, failing the test if invalid.
func ProviderID(t *testing.T, value string) provider.ProviderID {
	t.Helper()
	id, err := provider.NewProviderID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// ProviderName creates a provider.ProviderName from a string, failing the test if invalid.
func ProviderName(t *testing.T, value string) provider.ProviderName {
	t.Helper()
	name, err := provider.NewProviderName(value)
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// AuthProviderType creates a provider.AuthProviderType from a string, failing the test if invalid.
func AuthProviderType(t *testing.T, value string) provider.AuthProviderType {
	t.Helper()
	pt, err := provider.NewAuthProviderType(value)
	if err != nil {
		t.Fatal(err)
	}
	return pt
}

// IssuerURL creates a provider.IssuerURL from a string, failing the test if invalid.
func IssuerURL(t *testing.T, value string) provider.IssuerURL {
	t.Helper()
	url, err := provider.NewIssuerURL(value)
	if err != nil {
		t.Fatal(err)
	}
	return url
}

// ProviderClientID creates a provider.ClientID from a string, failing the test if invalid.
func ProviderClientID(t *testing.T, value string) provider.ClientID {
	t.Helper()
	id, err := provider.NewClientID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// EncryptedClientSecret creates a provider.EncryptedClientSecret from bytes, failing the test if invalid.
func EncryptedClientSecret(t *testing.T, value []byte) provider.EncryptedClientSecret {
	t.Helper()
	secret, err := provider.NewEncryptedClientSecret(value)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// RedirectURI creates a provider.RedirectURI from a string, failing the test if invalid.
func RedirectURI(t *testing.T, value string) provider.RedirectURI {
	t.Helper()
	uri, err := provider.NewRedirectURI(value)
	if err != nil {
		t.Fatal(err)
	}
	return uri
}

// Scope creates a provider.Scope from a string, failing the test if invalid.
func Scope(t *testing.T, value string) provider.Scope {
	t.Helper()
	scope, err := provider.NewScope(value)
	if err != nil {
		t.Fatal(err)
	}
	return scope
}
