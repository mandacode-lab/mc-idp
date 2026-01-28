package tx

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// extractEntTx extracts ent.Tx from repo.Tx
func ExtractEntTx(tx repo.Tx) *ent.Tx {
	if tx == nil {
		return nil
	}
	if etx, ok := tx.(*ent.Tx); ok {
		return etx
	}
	return nil
}
