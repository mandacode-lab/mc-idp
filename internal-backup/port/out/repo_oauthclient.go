package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type OAuthClientListFilter struct {
	ClientAppID *string
	Provider    *vo.Provider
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
	Create(ctx context.Context, tx Tx, client *entity.OAuthClient) (*entity.OAuthClient, error)
	Update(ctx context.Context, tx Tx, client *entity.OAuthClient) error
	Delete(ctx context.Context, tx Tx, client *entity.OAuthClient) error
}

type OAuthClientQueryRepository interface {
	FindByID(ctx context.Context, id vo.OAuthClientID) (*entity.OAuthClient, error)
	FindByPublicID(ctx context.Context, publicID vo.OAuthClientPublicID) (*entity.OAuthClient, error)
	FindByClientAppIDAndProvider(ctx context.Context, clientAppID string, provider vo.Provider) (*entity.OAuthClient, error)
	List(ctx context.Context, filter *OAuthClientListFilter, options *OAuthClientListOptions) ([]*entity.OAuthClient, int, error)
}
