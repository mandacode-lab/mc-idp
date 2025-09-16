package repository

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntTransactionManager struct {
	client *ent.Client
}

func NewEntTransactionManager(client *ent.Client) out.TransactionManager {
	return &EntTransactionManager{client: client}
}

func (tm *EntTransactionManager) WithTx(ctx context.Context, fn func(tx out.Tx) error) error {
	tx, err := tm.client.Tx(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return rollbackErr
		}
		return err
	}

	return tx.Commit()
}


func asEntTx(tx out.Tx) (*ent.Tx, error) {
	entTx, ok := tx.(*ent.Tx)
	if !ok {
		return nil, errors.New("invalid transaction type")
	}
	return entTx, nil
}
