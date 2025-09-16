package identify_user

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	oauthProviders       map[shared.Provider]out.OAuthAPI
	oauthClientQueryRepo out.OAuthClientQueryRepository
	userRepo             out.UserRepository
	userQueryRepo        out.UserQueryRepository
	userInfoRepo         out.UserInfoRepository
	userInfoQueryRepo    out.UserInfoQueryRepository
	clientAccessSvc      out.ClientAccessService
	txManager            out.TransactionManager
	hasher               out.Hasher
	kekProvider          out.KekProvider
	stateService         out.StateService
}

func NewUsecase(
	oauthProviders map[shared.Provider]out.OAuthAPI,
	oauthClientQueryRepo out.OAuthClientQueryRepository,
	userRepo out.UserRepository,
	userQueryRepo out.UserQueryRepository,
	userInfoRepo out.UserInfoRepository,
	userInfoQueryRepo out.UserInfoQueryRepository,
	clientAccessSvc out.ClientAccessService,
	txManager out.TransactionManager,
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
		clientAccessSvc:      clientAccessSvc,
		txManager:            txManager,
		hasher:               hasher,
		kekProvider:          kekProvider,
		stateService:         stateService,
	}
}
