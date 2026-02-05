package must

import (
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
)

// SigningKeyInternalID creates a signingkey.SigningKeyInternalID from an int, failing the test if invalid.
func SigningKeyInternalID(t *testing.T, value int) signingkey.SigningKeyInternalID {
	t.Helper()
	id, err := signingkey.NewSigningKeyInternalID(value)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// KeyID creates a signingkey.KeyID from a string, failing the test if invalid.
func KeyID(t *testing.T, value string) signingkey.KeyID {
	t.Helper()
	kid, err := signingkey.NewKeyID(value)
	if err != nil {
		t.Fatal(err)
	}
	return kid
}

// KeyAlgorithm creates a signingkey.KeyAlgorithm from a string, failing the test if invalid.
func KeyAlgorithm(t *testing.T, value string) signingkey.KeyAlgorithm {
	t.Helper()
	alg, err := signingkey.NewKeyAlgorithm(value)
	if err != nil {
		t.Fatal(err)
	}
	return alg
}

// SigningKeyEncryptedSecret creates a signingkey.EncryptedSecret from bytes, failing the test if invalid.
func SigningKeyEncryptedSecret(t *testing.T, value []byte) signingkey.EncryptedSecret {
	t.Helper()
	secret, err := signingkey.NewEncryptedSecret(value)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// PublicKey creates a signingkey.PublicKey from bytes, failing the test if invalid.
func PublicKey(t *testing.T, value []byte) signingkey.PublicKey {
	t.Helper()
	key, err := signingkey.NewPublicKey(value)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
