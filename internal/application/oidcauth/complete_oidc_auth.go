package oidcauth

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	usercomp "github.com/mandacode-com/mandacode-idp/internal/component/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/auth"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/token"
)

type CompleteOIDCAuthCmd struct {
	Code     string
	State    string
	ClientID client.ClientID
}

type CompleteOIDCAuthResult struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	User         user.User
}

type CompleteOIDCAuthService interface {
	Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error)
}

type completeOIDCAuthService struct {
	poolProviderRepo    repo.PoolProviderRepository
	providerRepo        repo.ProviderRepository
	authStore           auth.AuthTransactionStore
	userRepo            repo.UserRepository
	userProviderRepo    repo.UserProviderRepository
	poolRepo            repo.PoolRepository
	signingKeyRepo      repo.SigningKeyRepository
	txManager           repo.TxManager
	randGen             rand.Generator
	oidcProvider        oidc.OIDCProvider
	userRegComp         *usercomp.UserRegistrationComponent
	encryptor           encrypt.Encryptor
	accessTokenService  token.AccessTokenService
	refreshTokenService token.RefreshTokenService
}

func NewCompleteOIDCAuthService(
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
	authStore auth.AuthTransactionStore,
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	poolRepo repo.PoolRepository,
	signingKeyRepo repo.SigningKeyRepository,
	txManager repo.TxManager,
	randGen rand.Generator,
	oidcProvider oidc.OIDCProvider,
	userRegComp *usercomp.UserRegistrationComponent,
	encryptor encrypt.Encryptor,
	accessTokenService token.AccessTokenService,
	refreshTokenService token.RefreshTokenService,
) CompleteOIDCAuthService {
	return &completeOIDCAuthService{
		poolProviderRepo:    poolProviderRepo,
		providerRepo:        providerRepo,
		authStore:           authStore,
		userRepo:            userRepo,
		userProviderRepo:    userProviderRepo,
		poolRepo:            poolRepo,
		signingKeyRepo:      signingKeyRepo,
		txManager:           txManager,
		randGen:             randGen,
		oidcProvider:        oidcProvider,
		userRegComp:         userRegComp,
		encryptor:           encryptor,
		accessTokenService:  accessTokenService,
		refreshTokenService: refreshTokenService,
	}
}

var _ CompleteOIDCAuthService = (*completeOIDCAuthService)(nil)

func (s *completeOIDCAuthService) Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error) {
	authTx, err := s.authStore.Get(ctx, cmd.State)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to get auth transaction", err)
	}

	if authTx == nil {
		return nil, merr.New(merr.ErrBadRequest, "invalid state", nil)
	}

	defer func() {
		_ = s.authStore.Delete(ctx, cmd.State)
	}()

	// Validate client ID matches
	if authTx.ClientID != cmd.ClientID {
		return nil, merr.New(merr.ErrBadRequest, "client ID mismatch", nil)
	}

	// Fetch pool provider with attributes for validation
	poolProviderAttrView, err := s.poolProviderRepo.FindByPoolAndProviderWithAttr(ctx, authTx.PoolID, authTx.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}

	// Validate pool provider
	if poolProviderAttrView == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}
	if !poolProviderAttrView.Enabled {
		return nil, merr.New(merr.ErrBadRequest, "pool provider is disabled", nil)
	}

	// Find pool for audience
	pl, err := s.poolRepo.FindByID(ctx, authTx.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if pl == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	prov, err := s.providerRepo.FindByID(ctx, authTx.ProviderID)
	if err != nil {
		return nil, err
	}

	// Validate provider
	if prov == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}
	if !prov.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "provider is disabled", nil)
	}
	if !prov.IsOIDC() {
		return nil, merr.New(merr.ErrBadRequest, "provider is not OIDC", nil)
	}

	// Exchange code for tokens
	exInput := &oidc.ExchangeCodeInput{
		Code:         cmd.Code,
		RedirectURI:  authTx.RedirectURI,
		CodeVerifier: authTx.CodeVerifier,
	}
	exResult, err := s.oidcProvider.ExchangeCode(ctx, exInput)
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "failed to exchange code", err)
	}

	// Find or create user
	userProvider, err := s.userProviderRepo.FindByProviderIDAndProviderUID(ctx, authTx.ProviderID, userprovider.ProviderUID(exResult.Subject))
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user provider", err)
	}

	var usr *user.User
	if userProvider != nil {
		usr, err = s.userRepo.FindByID(ctx, userProvider.UserID())
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
		}
	} else {
		// Build attribute map using pool provider view with type validation
		attrMap := make(map[attr.AttributeID]user.UserAttribute)
		now := time.Now()

		// Get pool provider domain object to access mappings
		poolProvider, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, authTx.PoolID, authTx.ProviderID)
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
		}
		if poolProvider == nil {
			return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
		}

		for _, mapping := range poolProvider.Mappings() {
			providerValue, ok := exResult.Claims[string(mapping.ProviderAttrName())]
			if !ok {
				continue
			}

			// Get attribute from view
			attributeDef, exists := poolProviderAttrView.AttributeMappings[mapping.AttributeID()]
			if !exists || attributeDef == nil {
				return nil, merr.New(merr.ErrNotFound, "attribute not found", nil)
			}

			// Validate and convert provider value using domain service
			attrValueStr, err := attributeDef.ValidateAndConvertValue(providerValue)
			if err != nil {
				return nil, merr.New(merr.ErrBadRequest, "invalid attribute value", err)
			}

			attrMap[mapping.AttributeID()] = user.NewUserAttribute(mapping.AttributeID(), user.AttributeValue(attrValueStr), now, now)
		}

		// Register user within transaction
		err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
			usr, err = s.userRegComp.Register(
				ctx,
				tx,
				authTx.PoolID,
				authTx.ProviderID,
				userprovider.ProviderUID(exResult.Subject),
				attrMap,
			)
			return err
		})
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to register user", err)
		}
	}

	// Issue tokens using signing key
	signingKey, err := s.signingKeyRepo.FindActiveByPoolID(ctx, authTx.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find signing key", err)
	}
	if signingKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no active signing key found", nil)
	}

	// Decrypt secret
	secret, err := s.encryptor.Decrypt(signingKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt signing key", err)
	}

	// Issue access token
	accessTokenClaims := token.AccessTokenClaims{
		Subject:  usr.Subject(),
		Audience: pl.Audiences(),
		ClientID: authTx.ClientID,
		PoolID:   authTx.PoolID,
		Roles:    []user.Role{},
	}
	accessToken, err := s.accessTokenService.Issue(authTx.PoolID, secret, signingKey.Algorithm(), accessTokenClaims)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue access token", err)
	}

	// Issue refresh token
	refreshTokenInput := token.IssueRefreshTokenInput{
		UserID:     usr.ID(),
		Subject:    usr.Subject(),
		ClientID:   authTx.ClientID,
		PoolID:     authTx.PoolID,
		ProviderID: authTx.ProviderID,
	}
	refreshToken, err := s.refreshTokenService.Issue(authTx.PoolID, secret, signingKey.Algorithm(), refreshTokenInput)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue refresh token", err)
	}

	result := &CompleteOIDCAuthResult{
		AccessToken:  accessToken,
		IDToken:      exResult.IDToken,
		RefreshToken: refreshToken,
		User:         *usr,
	}

	return result, nil
}
