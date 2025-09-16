package oauth_client_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) UpdateOAuthClient(ctx context.Context, req *in.UpdateOAuthClientRequest) (*in.OAuthClientResponse, error) {
	var result *in.OAuthClientResponse
	err := uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Get existing client
		client, err := uc.oauthClientQueryRepo.FindByID(ctx, req.ClientID)
		if err != nil {
			return err
		}

		// Update OAuth secret if provided
		if req.OAuthSecret != nil {
			// Decrypt current DEK
			dek, err := uc.kekProvider.UnwrapDEK(ctx, client.DekWrapped(), client.DekNonce())
			if err != nil {
				return err
			}

			// Encrypt new OAuth secret
			oauthSecretBytes := []byte(*req.OAuthSecret)
			oauthSecretCt, oauthSecretNonce, err := uc.kekProvider.EncryptWithDEK(ctx, dek, oauthSecretBytes)
			if err != nil {
				return err
			}

			client.UpdateOAuthSecret(oauthSecretCt, oauthSecretNonce)
		}

		// Update redirect URI if provided
		if req.RedirectURI != nil {
			client.UpdateRedirectURI(*req.RedirectURI)
		}

		// Update scopes if provided
		if req.Scopes != nil {
			client.UpdateScopes(req.Scopes)
		}

		// Save updated client
		err = uc.oauthClientRepo.Update(ctx, tx, client)
		if err != nil {
			return err
		}

		result = &in.OAuthClientResponse{
			ID: client.ID(),
			OAuthClient: in.OAuthClient{
				ClientAppID:   client.ClientAppID(),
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
