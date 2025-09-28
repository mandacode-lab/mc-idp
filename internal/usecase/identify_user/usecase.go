package identifyuser

import (
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	oauthProviders       map[vo.Provider]out.OAuthProvider
	oauthClientQueryRepo out.OAuthClientQueryRepository
	userRepo             out.UserRepository
	userQueryRepo        out.UserQueryRepository
	userInfoRepo         out.UserInfoRepository
	userInfoQueryRepo    out.UserInfoQueryRepository
	clientVerifier       out.ClientVerifier
	txManager            out.TxManager
	hasher               out.Hasher
	kekProvider          out.KekProvider
	stateService         out.StateService
}

func NewUsecase(
	oauthProviders map[vo.Provider]out.OAuthProvider,
	oauthClientQueryRepo out.OAuthClientQueryRepository,
	userRepo out.UserRepository,
	userQueryRepo out.UserQueryRepository,
	userInfoRepo out.UserInfoRepository,
	userInfoQueryRepo out.UserInfoQueryRepository,
	clientVerifier out.ClientVerifier,
	txManager out.TxManager,
	hasher out.Hasher,
	kekProvider out.KekProvider,
	stateService out.StateService,
) in.IdentifyUserUsecase {
	return &Usecase{
		oauthProviders:       oauthProviders,
		oauthClientQueryRepo: oauthClientQueryRepo,
		userRepo:             userRepo,
		userQueryRepo:        userQueryRepo,
		userInfoRepo:         userInfoRepo,
		userInfoQueryRepo:    userInfoQueryRepo,
		clientVerifier:       clientVerifier,
		txManager:            txManager,
		hasher:               hasher,
		kekProvider:          kekProvider,
		stateService:         stateService,
	}
}
