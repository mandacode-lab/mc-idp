package tx

import (
	"context"
	"fmt"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type txManager struct {
	client *ent.Client
}

func NewTxManager(client *ent.Client) repo.TxManager {
	return &txManager{
		client: client,
	}
}

// WithTx executes a function within a transaction
func (m *txManager) WithTx(ctx context.Context, fn func(tx repo.Tx) error) error {
	tx, err := m.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
