package repo

import "context"

// Tx represents a transaction interface that repositories can use
type Tx interface {
	Rollback() error
	Commit() error
}

// TxManager manages transactions for repositories
type TxManager interface {
	WithTx(ctx context.Context, fn func(tx Tx) error) error
}
