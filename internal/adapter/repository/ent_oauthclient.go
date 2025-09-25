package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntOAuthClientRepository struct {
	client *ent.Client
}

func NewEntOAuthClientRepository(client *ent.Client) out.OAuthClientRepository {
	return &EntOAuthClientRepository{client: client}
}

func (r *EntOAuthClientRepository) Create(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) (*oauthclient.OAuthClient, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.OAuthClient.Create().
		SetPublicID(client.PublicID().Value()).
		SetSsamClientID(client.SSAMClientID().Value()).
		SetProvider(client.Provider()).
		SetOauthClientID(client.OAuthClientID().String()).
		SetOauthSecretCt(client.OAuthSecretCt()).
		SetOauthSecretNonce(client.OAuthSecretNonce()).
		SetDekWrapped(client.DekWrapped()).
		SetDekNonce(client.DekNonce()).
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

func (r *EntOAuthClientRepository) Update(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.OAuthClient.UpdateOneID(client.ID().Value()).
		SetOauthSecretCt(client.OAuthSecretCt()).
		SetOauthSecretNonce(client.OAuthSecretNonce()).
		SetDekWrapped(client.DekWrapped()).
		SetDekNonce(client.DekNonce()).
		SetRedirectURI(client.RedirectURI()).
		SetScopes(client.Scopes()).
		SetUpdatedAt(client.UpdatedAt()).
		Exec(ctx)
}

func (r *EntOAuthClientRepository) Delete(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.OAuthClient.DeleteOneID(client.ID().Value()).Exec(ctx)
}

func (r *EntOAuthClientRepository) toDomain(entClient *ent.OAuthClient) *oauthclient.OAuthClient {
	return oauthclient.NewOAuthClient(
		oauthclientval.NewID(entClient.ID),
		oauthclientval.NewPublicID(entClient.PublicID),
		sharedval.NewSSAMClientID(entClient.SsamClientID),
		entClient.Provider,
		oauthclientval.NewOAuthClientID(entClient.OauthClientID),
		entClient.OauthSecretCt,
		entClient.OauthSecretNonce,
		entClient.DekWrapped,
		entClient.DekNonce,
		entClient.DekRotatedAt,
		entClient.RedirectURI,
		entClient.Scopes,
		entClient.CreatedAt,
		entClient.UpdatedAt,
	)
}
