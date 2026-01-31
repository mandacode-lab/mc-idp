package tx

import (
	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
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
