package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
)

var (
	DefaultTestSigningKeyInternalID signingkey.SigningKeyInternalID
	DefaultTestKeyID              signingkey.KeyID
	DefaultTestKeyAlgorithm       signingkey.KeyAlgorithm
	DefaultTestKeySecret          signingkey.EncryptedSecret
	DefaultTestPublicKey          signingkey.PublicKey
)

func init() {
	var err error
	DefaultTestSigningKeyInternalID, err = signingkey.NewSigningKeyInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestKeyID, err = signingkey.NewKeyID("test-key-id-123")
	if err != nil {
		panic(err)
	}
	DefaultTestKeyAlgorithm, err = signingkey.NewKeyAlgorithm("RS256")
	if err != nil {
		panic(err)
	}
	DefaultTestKeySecret, err = signingkey.NewEncryptedSecret([]byte("encrypted-key-secret"))
	if err != nil {
		panic(err)
	}
	DefaultTestPublicKey, err = signingkey.NewPublicKey([]byte("public-key-bytes"))
	if err != nil {
		panic(err)
	}
}

type SigningKeyOption func(*signingKeyBuilder)

type signingKeyBuilder struct {
	id        *signingkey.SigningKeyInternalID
	kid       signingkey.KeyID
	algorithm signingkey.KeyAlgorithm
	secret    signingkey.EncryptedSecret
	public    *signingkey.PublicKey
	format    signingkey.KeyFormat
	createdAt time.Time
}

func SigningKey(opts ...SigningKeyOption) *signingkey.SigningKey {
	builder := &signingKeyBuilder{
		id:        &DefaultTestSigningKeyInternalID,
		kid:       DefaultTestKeyID,
		algorithm: DefaultTestKeyAlgorithm,
		secret:    DefaultTestKeySecret,
		public:    &DefaultTestPublicKey,
		format:    signingkey.KeyFormatPEM,
		createdAt: fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return signingkey.NewSigningKey(
		builder.id,
		builder.kid,
		builder.algorithm,
		builder.secret,
		builder.public,
		builder.format,
		builder.createdAt,
	)
}

// SigningKey Options

func WithSigningKeyInternalID(id signingkey.SigningKeyInternalID) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.id = &id
	}
}

func WithNoSigningKeyInternalID() SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.id = nil
	}
}

func WithKeyID(kid signingkey.KeyID) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.kid = kid
	}
}

func WithKeyAlgorithm(algorithm signingkey.KeyAlgorithm) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.algorithm = algorithm
	}
}

func WithKeySecret(secret signingkey.EncryptedSecret) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.secret = secret
	}
}

func WithPublicKey(public *signingkey.PublicKey) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.public = public
	}
}

func WithNoPublicKey() SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.public = nil
	}
}

func WithSigningKeyCreatedAt(createdAt time.Time) SigningKeyOption {
	return func(b *signingKeyBuilder) {
		b.createdAt = createdAt
	}
}
