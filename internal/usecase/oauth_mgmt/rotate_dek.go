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

		// Decrypt OAuth secret with old key
		oauthSecretBytes, err := uc.kekProvider.Decrypt(ctx, client.OAuthSecretEncrypted(), client.OAuthSecretNonce(), client.EncryptionKeyVersion())
		if err != nil {
			return err
		}

		// Re-encrypt OAuth secret with new key version
		newKeyVersion := "v2" // or whatever new version you want
		newOauthSecretEncrypted, newOauthSecretNonce, err := uc.kekProvider.Encrypt(ctx, oauthSecretBytes, newKeyVersion)
		if err != nil {
			return err
		}

		// Update client with new key version and re-encrypted secret
		client.UpdateOAuthSecret(newOauthSecretEncrypted, newOauthSecretNonce, newKeyVersion)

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
