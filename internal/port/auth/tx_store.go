package auth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type IssueCodeVerifierTransactionInput struct {
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	RedirectURI  string
	CodeVerifier string
}

type IssueCodeVerifierTransactionResult struct {
	State string
	Nonce string
}

type GetCodeVerifierTransactionResult struct {
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	Nonce        string
	RedirectURI  string
	CodeVerifier string
}

type AuthTransactionStore interface {
	IssueCodeVerifierTransaction(ctx context.Context, input IssueCodeVerifierTransactionInput) (*IssueCodeVerifierTransactionResult, error)
	GetCodeVerifierTransaction(ctx context.Context, state string) (*GetCodeVerifierTransactionResult, error)
}
