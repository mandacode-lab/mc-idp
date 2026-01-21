package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type CreateSigningKeyCmd struct {
	PoolID    pool.PoolID
	Algorithm signingkey.KeyAlgorithm
}

type CreateSigningKeyResult struct {
	KeyID signingkey.KeyID
}

type GetSigningKeyCmd struct {
	KeyID signingkey.KeyID
}

type GetSigningKeyResult struct {
	Key *signingkey.SigningKey
}

type RotateSigningKeyCmd struct {
	PoolID    pool.PoolID
	Algorithm signingkey.KeyAlgorithm
}

type RotateSigningKeyResult struct {
	OldKeyID signingkey.KeyID
	NewKeyID signingkey.KeyID
}

type DeleteSigningKeyCmd struct {
	KeyID signingkey.KeyID
}

type DeleteSigningKeyResult struct {
	Success bool
}

type ListSigningKeysCmd struct {
	PoolID  *pool.PoolID
	Active  *bool
	KeyID   *signingkey.KeyID
	Limit   int
	Offset  int
}

type ListSigningKeysResult struct {
	Keys []*signingkey.SigningKey
}

type GetActiveSigningKeyCmd struct {
	PoolID pool.PoolID
}

type GetActiveSigningKeyResult struct {
	Key *signingkey.SigningKey
}

type SigningKeyService interface {
	CreateSigningKey(ctx context.Context, input CreateSigningKeyCmd) (*CreateSigningKeyResult, error)
	GetSigningKey(ctx context.Context, input GetSigningKeyCmd) (*GetSigningKeyResult, error)
	RotateSigningKey(ctx context.Context, input RotateSigningKeyCmd) (*RotateSigningKeyResult, error)
	DeleteSigningKey(ctx context.Context, input DeleteSigningKeyCmd) (*DeleteSigningKeyResult, error)
	ListSigningKeys(ctx context.Context, input ListSigningKeysCmd) (*ListSigningKeysResult, error)
	GetActiveSigningKey(ctx context.Context, input GetActiveSigningKeyCmd) (*GetActiveSigningKeyResult, error)
}
