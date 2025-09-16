package oauth_client_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) CreateOAuthClient(ctx context.Context, req *in.CreateOAuthClientRequest) (*in.OAuthClientResponse, error) {
	var result *in.OAuthClientResponse
	err := uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Generate DEK for encrypting OAuth secret
		dekWrapped, dekNonce, err := uc.kekProvider.GenerateDEK(ctx)
		if err != nil {
			return err
		}

		// Unwrap DEK to encrypt OAuth secret
		dek, err := uc.kekProvider.UnwrapDEK(ctx, dekWrapped, dekNonce)
		if err != nil {
			return err
		}

		// Encrypt OAuth secret
		oauthSecretBytes := []byte(req.OAuthSecret)
		oauthSecretCt, oauthSecretNonce, err := uc.kekProvider.EncryptWithDEK(ctx, dek, oauthSecretBytes)
		if err != nil {
			return err
		}

		// Create new OAuth client entity
		newClient := oauthclient.DraftOAuthClient(
			req.ClientAppID,
			req.Provider,
			req.OAuthClientID,
			oauthSecretCt,
			oauthSecretNonce,
			dekWrapped,
			dekNonce,
			req.RedirectURI,
			req.Scopes,
		)

		// Save OAuth client
		savedClient, err := uc.oauthClientRepo.Create(ctx, tx, newClient)
		if err != nil {
			return err
		}

		// Convert to response
		result = &in.OAuthClientResponse{
			ID: savedClient.ID(),
			OAuthClient: in.OAuthClient{
				ClientAppID:   savedClient.ClientAppID(),
				Provider:      savedClient.Provider(),
				OAuthClientID: savedClient.OAuthClientID(),
				RedirectURI:   savedClient.RedirectURI(),
				Scopes:        savedClient.Scopes(),
				CreatedAt:     savedClient.CreatedAt(),
				UpdatedAt:     savedClient.UpdatedAt(),
			},
		}
		return nil
	})
	return result, err
}
