package signingkey

import (
	"errors"
	"slices"
	"time"
)

type SigningKeyInternalID string

func (i SigningKeyInternalID) String() string {
	return string(i)
}

func NewSigningKeyInternalID(value string) (SigningKeyInternalID, error) {
	if value == "" {
		return "", errors.New("signing key internal ID cannot be empty")
	}
	return SigningKeyInternalID(value), nil
}

type KeyID string

func (k KeyID) String() string {
	return string(k)
}

func NewKeyID(value string) (KeyID, error) {
	if value == "" {
		return "", errors.New("key ID cannot be empty")
	}
	return KeyID(value), nil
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

func NewKeyAlgorithm(value string) (KeyAlgorithm, error) {
	if value == "" {
		return "", errors.New("key algorithm cannot be empty")
	}
	algorithm := KeyAlgorithm(value)
	if err := algorithm.Validate(); err != nil {
		return "", err
	}
	return algorithm, nil
}

type EncryptedSecret []byte

// Bytes returns the encrypted secret as bytes
func (e EncryptedSecret) Bytes() []byte {
	return []byte(e)
}

func NewEncryptedSecret(value []byte) (EncryptedSecret, error) {
	if len(value) == 0 {
		return nil, errors.New("encrypted secret cannot be empty")
	}
	return EncryptedSecret(value), nil
}

type PublicKey []byte

// Bytes returns the public key as bytes
func (p PublicKey) Bytes() []byte {
	return []byte(p)
}

func NewPublicKey(value []byte) (PublicKey, error) {
	if len(value) == 0 {
		return nil, errors.New("public key cannot be empty")
	}
	return PublicKey(value), nil
}

// SigningKey represents a JWT signing key.
type SigningKey struct {
	id        SigningKeyInternalID
	kid       KeyID
	algorithm KeyAlgorithm
	secret    EncryptedSecret
	public    *PublicKey
	createdAt time.Time
}

func NewSigningKey(
	internalID SigningKeyInternalID,
	kid KeyID,
	algorithm KeyAlgorithm,
	secret EncryptedSecret,
	public *PublicKey,
	createdAt time.Time,
) *SigningKey {
	return &SigningKey{
		id:        internalID,
		kid:       kid,
		algorithm: algorithm,
		secret:    secret,
		public:    public,
		createdAt: createdAt,
	}
}

// Getters
func (s *SigningKey) InternalID() SigningKeyInternalID { return s.id }
func (s *SigningKey) KID() KeyID                       { return s.kid }
func (s *SigningKey) Algorithm() KeyAlgorithm          { return s.algorithm }
func (s *SigningKey) Secret() EncryptedSecret          { return s.secret }
func (s *SigningKey) Public() *PublicKey               { return s.public }
func (s *SigningKey) CreatedAt() time.Time             { return s.createdAt }
