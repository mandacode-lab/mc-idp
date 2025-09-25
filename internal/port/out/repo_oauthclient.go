package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type OAuthClientListFilter struct {
	ClientAppID *sharedval.SSAMClientID
	Provider    *sharedval.Provider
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
	Delete(ctx context.Context, tx Tx, client *oauthclient.OAuthClient) error
}

type OAuthClientQueryRepository interface {
	FindByID(ctx context.Context, id oauthclientval.ID) (*oauthclient.OAuthClient, error)
	FindByPublicID(ctx context.Context, publicID oauthclientval.PublicID) (*oauthclient.OAuthClient, error)
	FindByClientAppIDAndProvider(ctx context.Context, clientAppID sharedval.SSAMClientID, provider sharedval.Provider) (*oauthclient.OAuthClient, error)
	List(ctx context.Context, filter *OAuthClientListFilter, options *OAuthClientListOptions) ([]*oauthclient.OAuthClient, int, error)
}
