package oauth_client_management

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	oauthClientRepo      out.OAuthClientRepository
	oauthClientQueryRepo out.OAuthClientQueryRepository
	txManager            out.TransactionManager
	hasher               out.Hasher
	kekProvider          out.KekProvider
}

func NewUsecase(
	oauthClientRepo out.OAuthClientRepository,
	oauthClientQueryRepo out.OAuthClientQueryRepository,
	txManager out.TransactionManager,
	hasher out.Hasher,
	kekProvider out.KekProvider,
) in.OAuthClientManagementUsecase {
	return &Usecase{
		oauthClientRepo:      oauthClientRepo,
		oauthClientQueryRepo: oauthClientQueryRepo,
		txManager:            txManager,
		hasher:               hasher,
		kekProvider:          kekProvider,
	}
}
