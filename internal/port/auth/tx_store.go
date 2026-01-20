package auth

import "context"

type CodeVerifierTransaction struct {
	Nonce        string
	CodeVerifier string
}

type IssueCodeVerifierTransactionCmd struct {
	CodeVerifier string
}

type IssueCodeVerifierTransactionResult struct {
	State       string
	Transaction CodeVerifierTransaction
}

type AuthTransactionStore interface {
	IssueCodeVerifierTransaction(ctx context.Context, cmd IssueCodeVerifierTransactionCmd) (*IssueCodeVerifierTransactionResult, error)
	GetCodeVerifierTransaction(ctx context.Context, state string) (*CodeVerifierTransaction, error)
}
