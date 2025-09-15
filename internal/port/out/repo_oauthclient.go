package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

type OAuthClientListFilter struct {
	ClientAppID *oauthclientval.ClientAppID
	Provider    *shared.Provider
}

type OAuthClientListOrder string

const (
	OAuthClientListOrderCreatedAtAsc  OAuthClientListOrder = "created_at_asc"
	OAuthClientListOrderCreatedAtDesc OAuthClientListOrder = "created_at_desc"
)

type OAuthClientListOptions struct {
	Limit  int
	Offset int
	Order  OAuthClientListOrder
}

type OAuthClientRepository interface {
	Create(ctx context.Context, tx Tx, client *oauthclient.OAuthClient) (*oauthclient.OAuthClient, error)
	Update(ctx context.Context, tx Tx, client *oauthclient.OAuthClient) error
	FindByID(ctx context.Context, id oauthclientval.ID) (*oauthclient.OAuthClient, error)
	Delete(ctx context.Context, tx Tx, client *oauthclient.OAuthClient) error
}

type OAuthClientQueryRepository interface {
	FindByID(ctx context.Context, id oauthclientval.ID) (*oauthclient.OAuthClient, error)
	FindByClientAppIDAndProvider(ctx context.Context, clientAppID oauthclientval.ClientAppID, provider shared.Provider) (*oauthclient.OAuthClient, error)
	FindByClientAppID(ctx context.Context, clientAppID oauthclientval.ClientAppID) ([]*oauthclient.OAuthClient, error)
	List(ctx context.Context, filter *OAuthClientListFilter, options *OAuthClientListOptions) ([]*oauthclient.OAuthClient, int, error)
}
