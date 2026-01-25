package oidcauth

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/component/auth"
	compmap "github.com/mandacode-com/mandacode-idp/internal/component/mapping"
	usercomp "github.com/mandacode-com/mandacode-idp/internal/component/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/session"
	porttoken "github.com/mandacode-com/mandacode-idp/internal/port/token"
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
	authSessionManager    *auth.AuthSessionManagerComponent
	poolProviderResolver  *auth.PoolProviderResolverComponent
	poolProviderValidator *auth.PoolProviderValidatorComponent
	attributeMapper       *compmap.AttributeMapperComponent
	userRepo              repo.UserRepository
	userProviderRepo      repo.UserProviderRepository
	tokenPolicyRepo       repo.TokenPolicyRepository
	txManager             repo.TxManager
	oidcProvider          oidc.OIDCProvider
	userRegComp           *usercomp.UserRegistrationComponent
	encryptor             encrypt.Encryptor
	accessTokenService    porttoken.AccessTokenService
	refreshTokenService   porttoken.RefreshTokenService
	refreshTokenStore     session.RefreshTokenStore
}

func NewCompleteOIDCAuthService(
	authSessionManager *auth.AuthSessionManagerComponent,
	poolProviderResolver *auth.PoolProviderResolverComponent,
	poolProviderValidator *auth.PoolProviderValidatorComponent,
	attributeMapper *compmap.AttributeMapperComponent,
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	tokenPolicyRepo repo.TokenPolicyRepository,
	txManager repo.TxManager,
	oidcProvider oidc.OIDCProvider,
	userRegComp *usercomp.UserRegistrationComponent,
	encryptor encrypt.Encryptor,
	accessTokenService porttoken.AccessTokenService,
	refreshTokenService porttoken.RefreshTokenService,
	refreshTokenStore session.RefreshTokenStore,
) CompleteOIDCAuthService {
	return &completeOIDCAuthService{
		authSessionManager:    authSessionManager,
		poolProviderResolver:  poolProviderResolver,
		poolProviderValidator: poolProviderValidator,
		attributeMapper:       attributeMapper,
		userRepo:              userRepo,
		userProviderRepo:      userProviderRepo,
		tokenPolicyRepo:       tokenPolicyRepo,
		txManager:             txManager,
		oidcProvider:          oidcProvider,
		userRegComp:           userRegComp,
		encryptor:             encryptor,
		accessTokenService:    accessTokenService,
		refreshTokenService:   refreshTokenService,
		refreshTokenStore:     refreshTokenStore,
	}
}

var _ CompleteOIDCAuthService = (*completeOIDCAuthService)(nil)

func (s *completeOIDCAuthService) Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error) {
	// Get and delete auth session
	authTx, err := s.authSessionManager.GetAndDelete(ctx, auth.GetAndDeleteAuthSessionInput{
		State:    cmd.State,
		ClientID: cmd.ClientID,
	})
	if err != nil {
		return nil, err
	}

	// Resolve pool and provider
	resolveResult, err := s.poolProviderResolver.Resolve(ctx, auth.ResolvePoolAndProviderInput{
		PoolID:     authTx.PoolID,
		ProviderID: authTx.ProviderID,
	})
	if err != nil {
		return nil, err
	}

	// Validate provider
	if !resolveResult.Provider.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "provider is disabled", nil)
	}
	if !resolveResult.Provider.IsOIDC() {
		return nil, merr.New(merr.ErrBadRequest, "provider is not OIDC", nil)
	}

	// Validate pool provider with attributes
	poolProviderAttrView, err := s.poolProviderValidator.ValidateWithAttr(ctx, auth.ValidatePoolAndProviderInput{
		PoolInternalID:     resolveResult.PoolInternal,
		ProviderInternalID: resolveResult.ProviderInternal,
	})
	if err != nil {
		return nil, err
	}

	// Exchange code for tokens
	encryptedClientSecret := resolveResult.Provider.OIDC().ClientSecret()
	clientSecret, err := s.encryptor.Decrypt(encryptedClientSecret)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt client secret", err)
	}
	exInput := &oidc.ExchangeCodeInput{
		IssureURL:    resolveResult.Provider.OIDC().IssuerURL(),
		RedirectURI:  authTx.RedirectURI,
		ClientID:     resolveResult.Provider.OIDC().ClientID(),
		ClientSecret: clientSecret,
		Scopes:       resolveResult.Provider.OIDC().Scopes(),
		Code:         cmd.Code,
		CodeVerifier: authTx.CodeVerifier,
	}
	exResult, err := s.oidcProvider.ExchangeCode(ctx, exInput)
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "failed to exchange code", err)
	}

	// Find or create user
	userProvider, err := s.userProviderRepo.FindByProviderIDAndProviderUID(ctx, resolveResult.ProviderInternal, exResult.Subject)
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
		// Map attributes from provider claims
		attrMap, err := s.attributeMapper.Map(ctx, compmap.MapAttributesInput{
			PoolProvider:     poolProviderAttrView.PoolProvider,
			AttributeDetails: poolProviderAttrView.AttributeDetails,
			ProviderClaims:   exResult.Claims,
		})
		if err != nil {
			return nil, err
		}

		// Register user within transaction
		err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
			usr, err = s.userRegComp.Register(
				ctx,
				tx,
				authTx.PoolID,
				authTx.ProviderID,
				exResult.Subject,
				attrMap,
			)
			return err
		})
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to register user", err)
		}
	}

	// Get token policies
	policyViews, err := s.tokenPolicyRepo.FindViewsByPoolID(ctx, authTx.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find token policies", err)
	}

	accessPolicyView := policyViews[tokenpolicy.TokenTypeAccess]
	if accessPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "access token policy not found", nil)
	}
	if accessPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for access token", nil)
	}

	refreshPolicyView := policyViews[tokenpolicy.TokenTypeRefresh]
	if refreshPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "refresh token policy not found", nil)
	}
	if refreshPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for refresh token", nil)
	}

	// Decrypt signing keys
	accessSecret, err := s.encryptor.Decrypt(accessPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt access signing key", err)
	}
	refreshSecret, err := s.encryptor.Decrypt(refreshPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt refresh signing key", err)
	}

	// Prepare audiences
	audiences := make([]domain.Audience, len(accessPolicyView.TokenPolicy.Audiences()))
	for i, a := range accessPolicyView.TokenPolicy.Audiences() {
		aud, err := domain.NewAudience(a.String())
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "invalid audience", err)
		}
		audiences[i] = aud
	}

	// Issue access token
	accessSigningKey := porttoken.SigningKey{
		Algorithm: accessPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    accessSecret,
	}
	accessClaims := porttoken.AccessTokenClaims{
		Issuer:   resolveResult.Pool.Issuer(),
		Subject:  usr.Subject(),
		Audience: audiences,
		ClientID: authTx.ClientID,
		PoolID:   authTx.PoolID,
		Roles:    []user.Role{},
	}
	accessPolicy := porttoken.TokenPolicy{
		TTL: accessPolicyView.TokenPolicy.Duration(),
	}
	accessToken, err := s.accessTokenService.Issue(accessSigningKey, accessClaims, accessPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue access token", err)
	}

	// Issue refresh token
	refreshSigningKey := porttoken.SigningKey{
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    refreshSecret,
	}
	refreshClaims := porttoken.RefreshTokenClaims{
		Subject: usr.Subject(),
	}
	refreshPolicy := porttoken.TokenPolicy{
		TTL: refreshPolicyView.TokenPolicy.Duration(),
	}
	refreshToken, err := s.refreshTokenService.Issue(refreshSigningKey, refreshClaims, refreshPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue refresh token", err)
	}

	// Save refresh session
	refreshSessionData := &session.RefreshSessionData{
		Issuer:     resolveResult.Pool.Issuer(),
		Subject:    usr.Subject(),
		PoolID:     authTx.PoolID,
		ProviderID: authTx.ProviderID,
		ClientID:   authTx.ClientID,
		Audience:   audiences,
		Roles:      []user.Role{},
		IssuedAt:   time.Now(),
	}
	if err := s.refreshTokenStore.Set(ctx, refreshToken, refreshSessionData); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to save refresh session", err)
	}

	return &CompleteOIDCAuthResult{
		AccessToken:  accessToken,
		IDToken:      exResult.IDToken,
		RefreshToken: refreshToken,
		User:         *usr,
	}, nil
}
