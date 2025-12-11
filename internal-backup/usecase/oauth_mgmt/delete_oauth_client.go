package oauthmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) DeleteOAuthClient(ctx context.Context, req *in.DeleteOAuthClientRequest) error {
	return uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Get client first
		client, err := uc.oauthClientQueryRepo.FindByPublicID(ctx, req.ClientID)
		if err != nil {
			return err
		}
		return uc.oauthClientRepo.Delete(ctx, tx, client)
	})
}
