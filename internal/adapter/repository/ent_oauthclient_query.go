package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/ent"
	entoauthclient "github.com/mandacode-com/mandacode-idp/ent/oauthclient"
	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntOAuthClientQueryRepository struct {
	client *ent.Client
}

func NewEntOAuthClientQueryRepository(client *ent.Client) out.OAuthClientQueryRepository {
	return &EntOAuthClientQueryRepository{client: client}
}

func (r *EntOAuthClientQueryRepository) FindByID(ctx context.Context, id oauthclientval.ID) (*oauthclient.OAuthClient, error) {
	entClient, err := r.client.OAuthClient.Get(ctx, id.Value())
	if err != nil {
		return nil, err
	}

	return r.toDomain(entClient), nil
}

func (r *EntOAuthClientQueryRepository) FindByClientAppIDAndProvider(ctx context.Context, clientAppID sharedval.ClientAppID, provider sharedval.Provider) (*oauthclient.OAuthClient, error) {
	entClient, err := r.client.OAuthClient.Query().
		Where(
			entoauthclient.ClientAppID(clientAppID.Value()),
			entoauthclient.ProviderEQ(provider),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entClient), nil
}

func (r *EntOAuthClientQueryRepository) List(ctx context.Context, filter *out.OAuthClientListFilter, options *out.OAuthClientListOptions) ([]*oauthclient.OAuthClient, int, error) {
	query := r.client.OAuthClient.Query()

	// Apply filters
	if filter.ClientAppID != nil {
		query = query.Where(entoauthclient.ClientAppID(filter.ClientAppID.Value()))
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
	clients := make([]*oauthclient.OAuthClient, len(entClients))
	for i, entClient := range entClients {
		clients[i] = r.toDomain(entClient)
	}

	return clients, total, nil
}

func (r *EntOAuthClientQueryRepository) toDomain(entClient *ent.OAuthClient) *oauthclient.OAuthClient {
	return oauthclient.NewOAuthClient(
		oauthclientval.NewID(entClient.ID),
		sharedval.NewClientAppID(entClient.ClientAppID),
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
