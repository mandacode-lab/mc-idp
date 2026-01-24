package signingkey

import (
	"errors"
	"slices"
)

type SigningKeyInternalID string

func (i SigningKeyInternalID) String() string {
	return string(i)
}

type KeyID string

func (k KeyID) String() string {
	return string(k)
}

// KeyAlgorithm represents supported JWT signing algorithms
type KeyAlgorithm string

const (
	// RSA algorithms
	AlgorithmRS256 KeyAlgorithm = "RS256"
	AlgorithmRS384 KeyAlgorithm = "RS384"
	AlgorithmRS512 KeyAlgorithm = "RS512"
)

func (a KeyAlgorithm) String() string {
	return string(a)
}

func (a KeyAlgorithm) Values() []string {
	return []string{
		string(AlgorithmRS256), string(AlgorithmRS384), string(AlgorithmRS512),
	}
}

func (a KeyAlgorithm) Validate() error {
	if !slices.Contains(a.Values(), string(a)) {
		return errors.New("invalid key algorithm")
	}
	return nil
}

// KeyStatus represents the lifecycle state of a signing key
type KeyStatus string

const (
	KeyStatusActive  KeyStatus = "ACTIVE"  // Currently used for signing
	KeyStatusRotated KeyStatus = "ROTATED" // Old key, still valid for verification (grace period)
	KeyStatusRevoked KeyStatus = "REVOKED" // No longer valid
)

func (s KeyStatus) String() string {
	return string(s)
}

func (s KeyStatus) Values() []string {
	return []string{
		string(KeyStatusActive),
		string(KeyStatusRotated),
		string(KeyStatusRevoked),
	}
}

func (s KeyStatus) Validate() error {
	if !slices.Contains(s.Values(), string(s)) {
		return errors.New("invalid key status")
	}
	return nil
}

type EncryptedSecret []byte

// Bytes returns the encrypted secret as bytes
func (e EncryptedSecret) Bytes() []byte {
	return []byte(e)
}

type PublicKey []byte

// Bytes returns the public key as bytes
func (p PublicKey) Bytes() []byte {
	return []byte(p)
}
