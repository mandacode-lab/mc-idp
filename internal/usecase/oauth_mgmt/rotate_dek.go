package oauthmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) RotateDek(ctx context.Context, req *in.RotateDekRequest) (*in.OAuthClientResponse, error) {
	var result *in.OAuthClientResponse
	err := uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Get existing client
		client, err := uc.oauthClientQueryRepo.FindByPublicID(ctx, req.ClientID)
		if err != nil {
			return err
		}

		// Decrypt OAuth secret with old DEK
		oldDek, err := uc.kekProvider.UnwrapDEK(ctx, client.DekWrapped(), client.DekNonce())
		if err != nil {
			return err
		}

		oauthSecretBytes, err := uc.kekProvider.DecryptWithDEK(ctx, oldDek, client.OAuthSecretCt(), client.OAuthSecretNonce())
		if err != nil {
			return err
		}

		// Generate new DEK
		newDekWrapped, newDekNonce, err := uc.kekProvider.GenerateDEK(ctx)
		if err != nil {
			return err
		}

		// Unwrap new DEK to encrypt OAuth secret
		newDek, err := uc.kekProvider.UnwrapDEK(ctx, newDekWrapped, newDekNonce)
		if err != nil {
			return err
		}

		// Re-encrypt OAuth secret with new DEK
		newOauthSecretCt, newOauthSecretNonce, err := uc.kekProvider.EncryptWithDEK(ctx, newDek, oauthSecretBytes)
		if err != nil {
			return err
		}

		// Update client with new DEK and re-encrypted secret
		client.RotateDek(newDekWrapped, newDekNonce)
		client.UpdateOAuthSecret(newOauthSecretCt, newOauthSecretNonce)

		// Save updated client
		err = uc.oauthClientRepo.Update(ctx, tx, client)
		if err != nil {
			return err
		}

		result = &in.OAuthClientResponse{
			ID: client.PublicID(),
			OAuthClient: in.OAuthClient{
				ClientAppID:   client.SSAMClientID(),
				Provider:      client.Provider(),
				OAuthClientID: client.OAuthClientID(),
				RedirectURI:   client.RedirectURI(),
				Scopes:        client.Scopes(),
				CreatedAt:     client.CreatedAt(),
				UpdatedAt:     client.UpdatedAt(),
			},
		}
		return nil
	})
	return result, err
}
