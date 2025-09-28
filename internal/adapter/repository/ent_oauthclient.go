package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntOAuthClientRepository struct {
	client *ent.Client
}

func NewEntOAuthClientRepository(client *ent.Client) out.OAuthClientRepository {
	return &EntOAuthClientRepository{client: client}
}

func (r *EntOAuthClientRepository) Create(ctx context.Context, tx out.Tx, client *entity.OAuthClient) (*entity.OAuthClient, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.OAuthClient.Create().
		SetPublicID(client.PublicID().Value()).
		SetSsamClientID(client.SSAMClientID()).
		SetProvider(client.Provider()).
		SetOauthClientID(client.OAuthClientID()).
		SetOauthSecretEncrypted(client.OAuthSecretEncrypted()).
		SetOauthSecretNonce(client.OAuthSecretNonce()).
		SetEncryptionKeyVersion(client.EncryptionKeyVersion()).
		SetRedirectURI(client.RedirectURI()).
		SetScopes(client.Scopes()).
		SetCreatedAt(client.CreatedAt()).
		SetUpdatedAt(client.UpdatedAt()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(created), nil
}

func (r *EntOAuthClientRepository) Update(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.OAuthClient.UpdateOneID(client.ID().Value()).
		SetOauthSecretEncrypted(client.OAuthSecretEncrypted()).
		SetOauthSecretNonce(client.OAuthSecretNonce()).
		SetEncryptionKeyVersion(client.EncryptionKeyVersion()).
		SetRedirectURI(client.RedirectURI()).
		SetScopes(client.Scopes()).
		SetUpdatedAt(client.UpdatedAt()).
		Exec(ctx)
}

func (r *EntOAuthClientRepository) Delete(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.OAuthClient.DeleteOneID(client.ID().Value()).Exec(ctx)
}

func (r *EntOAuthClientRepository) toDomain(entClient *ent.OAuthClient) *entity.OAuthClient {
	return entity.NewOAuthClient(
		vo.NewOAuthClientID(entClient.ID),
		vo.NewOAuthClientPublicID(entClient.PublicID),
		entClient.SsamClientID,
		entClient.Provider,
		entClient.OauthClientID,
		entClient.OauthSecretEncrypted,
		entClient.OauthSecretNonce,
		entClient.EncryptionKeyVersion,
		entClient.RedirectURI,
		entClient.Scopes,
		entClient.CreatedAt,
		entClient.UpdatedAt,
	)
}

