package oauthmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) CreateOAuthClient(ctx context.Context, req *in.CreateOAuthClientRequest) (*in.OAuthClientResponse, error) {
	var result *in.OAuthClientResponse
	err := uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Encrypt OAuth secret with KEK
		keyVersion := "default"
		oauthSecretBytes := []byte(req.OAuthSecret)
		oauthSecretEncrypted, oauthSecretNonce, err := uc.kekProvider.Encrypt(ctx, oauthSecretBytes, keyVersion)
		if err != nil {
			return err
		}

		// Create new OAuth client entity
		newClient := entity.DraftOAuthClient(
			req.ClientAppID,
			req.Provider,
			req.OAuthClientID,
			oauthSecretEncrypted,
			oauthSecretNonce,
			keyVersion,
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
			ID: savedClient.PublicID(),
			OAuthClient: in.OAuthClient{
				ClientAppID:   savedClient.SSAMClientID(),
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
