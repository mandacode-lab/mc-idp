package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/ent"
	entoauthclient "github.com/mandacode-com/mandacode-idp/ent/oauthclient"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntOAuthClientQueryRepository struct {
	client *ent.Client
}

func NewEntOAuthClientQueryRepository(client *ent.Client) out.OAuthClientQueryRepository {
	return &EntOAuthClientQueryRepository{client: client}
}

func (r *EntOAuthClientQueryRepository) FindByID(ctx context.Context, id vo.OAuthClientID) (*entity.OAuthClient, error) {
	entClient, err := r.client.OAuthClient.Get(ctx, id.Value())
	if err != nil {
		return nil, err
	}

	return r.toDomain(entClient), nil
}

func (r *EntOAuthClientQueryRepository) FindByPublicID(ctx context.Context, publicID vo.OAuthClientPublicID) (*entity.OAuthClient, error) {
	entClient, err := r.client.OAuthClient.Query().
		Where(entoauthclient.PublicID(publicID.Value())).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entClient), nil
}

func (r *EntOAuthClientQueryRepository) FindByClientAppIDAndProvider(ctx context.Context, clientAppID string, provider vo.Provider) (*entity.OAuthClient, error) {
	entClient, err := r.client.OAuthClient.Query().
		Where(
			entoauthclient.SsamClientID(clientAppID),
			entoauthclient.ProviderEQ(provider),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entClient), nil
}

func (r *EntOAuthClientQueryRepository) List(ctx context.Context, filter *out.OAuthClientListFilter, options *out.OAuthClientListOptions) ([]*entity.OAuthClient, int, error) {
	query := r.client.OAuthClient.Query()

	// Apply filters
	if filter.ClientAppID != nil {
		query = query.Where(entoauthclient.SsamClientID(*filter.ClientAppID))
	}
	if filter.Provider != nil {
		query = query.Where(entoauthclient.ProviderEQ(*filter.Provider))
	}

	// Apply ordering
	switch options.Order {
	case out.OAuthClientListOrderCreatedAtAsc:
		query = query.Order(entoauthclient.ByCreatedAt(sql.OrderAsc()))
	case out.OAuthClientListOrderCreatedAtDesc:
		query = query.Order(entoauthclient.ByCreatedAt(sql.OrderDesc()))
	default:
		query = query.Order(entoauthclient.ByCreatedAt(sql.OrderDesc()))
	}

	// Get total count
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and get results
	entClients, err := query.
		Offset(options.Offset).
		Limit(options.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Convert to domain objects
	clients := make([]*entity.OAuthClient, len(entClients))
	for i, entClient := range entClients {
		clients[i] = r.toDomain(entClient)
	}

	return clients, total, nil
}

func (r *EntOAuthClientQueryRepository) toDomain(entClient *ent.OAuthClient) *entity.OAuthClient {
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
