package identifyuser

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/service"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	oauthProviders       map[sharedval.Provider]out.OAuthAPI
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
	userInfoService      *service.UserInfoService
}

func NewUsecase(
	oauthProviders map[sharedval.Provider]out.OAuthAPI,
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
	// Initialize domain services (pure business logic, no infrastructure dependencies)
	userInfoService := service.NewUserInfoService()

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
		userInfoService:      userInfoService,
	}
}
