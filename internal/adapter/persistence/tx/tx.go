package tx

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

var _ repo.Tx = (*EntTx)(nil)
var _ repo.TxManager = (*TxManager)(nil)

// EntTx wraps ent.Tx to implement repo.Tx interface.
type EntTx struct {
	tx *ent.Tx
}

// NewEntTx creates a new EntTx wrapper.
func NewEntTx(tx *ent.Tx) *EntTx {
	return &EntTx{tx: tx}
}

// Rollback rolls back the transaction.
func (t *EntTx) Rollback() error {
	return t.tx.Rollback()
}

// Commit commits the transaction.
func (t *EntTx) Commit() error {
	return t.tx.Commit()
}

// Unwrap returns the underlying ent.Tx.
func (t *EntTx) Unwrap() *ent.Tx {
	return t.tx
}

// TxManager implements repo.TxManager using ent.
type TxManager struct {
	client *ent.Client
}

// NewTxManager creates a new TxManager.
func NewTxManager(client *ent.Client) *TxManager {
	return &TxManager{client: client}
}

// WithTx executes the given function within a transaction.
func (m *TxManager) WithTx(ctx context.Context, fn func(tx repo.Tx) error) error {
	entTx, err := m.client.Tx(ctx)
	if err != nil {
		return err
	}

	t := NewEntTx(entTx)
	if err := fn(t); err != nil {
		if rbErr := t.Rollback(); rbErr != nil {
			return rbErr
		}
		return err
	}

	return t.Commit()
}

// ExtractEntTx extracts the underlying ent.Tx from repo.Tx.
func ExtractEntTx(t repo.Tx) *ent.Tx {
	if entTx, ok := t.(*EntTx); ok {
		return entTx.Unwrap()
	}
	return nil
}
