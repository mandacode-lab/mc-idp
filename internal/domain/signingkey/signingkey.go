package signingkey

import (
	"errors"
	"slices"
	"time"
)

// SigningKey represents a JWT signing key.
type SigningKey struct {
	id        *SigningKeyInternalID
	kid       KeyID
	algorithm KeyAlgorithm
	secret    EncryptedSecret
	public    *PublicKey
	format    KeyFormat
	createdAt time.Time
}

func NewSigningKey(
	id *SigningKeyInternalID,
	kid KeyID,
	algorithm KeyAlgorithm,
	secret EncryptedSecret,
	public *PublicKey,
	format KeyFormat,
	createdAt time.Time,
) *SigningKey {
	return &SigningKey{
		id:        id,
		kid:       kid,
		algorithm: algorithm,
		secret:    secret,
		public:    public,
		format:    format,
		createdAt: createdAt,
	}
}

// Getters
func (s *SigningKey) ID() *SigningKeyInternalID { return s.id }
func (s *SigningKey) KID() KeyID                { return s.kid }
func (s *SigningKey) Algorithm() KeyAlgorithm   { return s.algorithm }
func (s *SigningKey) Secret() EncryptedSecret   { return s.secret }
func (s *SigningKey) Public() *PublicKey        { return s.public }
func (s *SigningKey) Format() KeyFormat         { return s.format }
func (s *SigningKey) CreatedAt() time.Time      { return s.createdAt }

type SigningKeyInternalID int

func (i SigningKeyInternalID) Int() int {
	return int(i)
}

func NewSigningKeyInternalID(value int) (SigningKeyInternalID, error) {
	if value <= 0 {
		return 0, errors.New("signing key internal ID must be positive")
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

// KeyFormat represents the format of the public key storage
type KeyFormat string

const (
	KeyFormatPEM KeyFormat = "PEM"
	KeyFormatDER KeyFormat = "DER"
)

func (k KeyFormat) String() string {
	return string(k)
}

func (k KeyFormat) Values() []string {
	return []string{string(KeyFormatPEM), string(KeyFormatDER)}
}

func (k KeyFormat) Validate() error {
	if !slices.Contains(k.Values(), string(k)) {
		return errors.New("invalid key format")
	}
	return nil
}

func NewKeyFormat(value string) (KeyFormat, error) {
	if value == "" {
		return "", errors.New("key format cannot be empty")
	}
	format := KeyFormat(value)
	if err := format.Validate(); err != nil {
		return "", err
	}
	return format, nil
}
