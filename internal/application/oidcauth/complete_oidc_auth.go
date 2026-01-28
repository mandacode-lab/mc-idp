package oidcauth

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/component/auth"
	"github.com/mandacode-com/mandacode-idp/internal/component/profile"
	"github.com/mandacode-com/mandacode-idp/internal/component/token"
	"github.com/mandacode-com/mandacode-idp/internal/component/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/session"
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
}

type CompleteOIDCAuthService interface {
	Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error)
}

type completeOIDCAuthService struct {
	authSessionManager *auth.AuthSessionManagerComponent
	userCreator        user.UserCreatorComponent
	claimMapper        profile.ClaimMapperComponent
	tokenSetIssuer     token.TokenSetIssuerComponent
	userRepo           repo.UserRepository
	profileRepo        repo.ProfileRepository
	poolProviderRepo   repo.PoolProviderRepository
	clientRepo         repo.ClientRepository
	txManager          repo.TxManager
	oidcProvider       oidc.OIDCProvider
	encryptor          encrypt.Encryptor
	refreshTokenStore  session.RefreshTokenStore
}

func NewCompleteOIDCAuthService(
	authSessionManager *auth.AuthSessionManagerComponent,
	userCreator user.UserCreatorComponent,
	claimMapper profile.ClaimMapperComponent,
	tokenSetIssuer token.TokenSetIssuerComponent,
	userRepo repo.UserRepository,
	profileRepo repo.ProfileRepository,
	poolProviderRepo repo.PoolProviderRepository,
	clientRepo repo.ClientRepository,
	txManager repo.TxManager,
	oidcProvider oidc.OIDCProvider,
	encryptor encrypt.Encryptor,
	refreshTokenStore session.RefreshTokenStore,
) CompleteOIDCAuthService {
	return &completeOIDCAuthService{
		authSessionManager: authSessionManager,
		userCreator:        userCreator,
		claimMapper:        claimMapper,
		tokenSetIssuer:     tokenSetIssuer,
		userRepo:           userRepo,
		profileRepo:        profileRepo,
		poolProviderRepo:   poolProviderRepo,
		clientRepo:         clientRepo,
		txManager:          txManager,
		oidcProvider:       oidcProvider,
		encryptor:          encryptor,
		refreshTokenStore:  refreshTokenStore,
	}
}

func (s *completeOIDCAuthService) Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error) {
	// Get and delete auth session
	authTx, err := s.authSessionManager.GetAndDelete(ctx, auth.GetAndDeleteAuthSessionInput{
		State:    cmd.State,
		ClientID: cmd.ClientID,
	})
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "invalid or expired auth session", err)
	}

	// Resolve pool, provider, and pool provider
	fullPoolProvider, err := s.poolProviderRepo.FindFullByPoolAndProvider(ctx, authTx.PoolID, authTx.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}
	if fullPoolProvider == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	poolEntity := fullPoolProvider.Pool
	providerEntity := fullPoolProvider.Provider
	poolProvider := fullPoolProvider.PoolProvider

	// Validate pool provider is enabled
	if !poolProvider.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "pool provider is disabled", nil)
	}
	if !providerEntity.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "provider is disabled", nil)
	}
	if !providerEntity.IsOIDC() {
		return nil, merr.New(merr.ErrBadRequest, "provider is not OIDC", nil)
	}

	// Exchange code for tokens
	providerOIDC := providerEntity.OIDC()
	encryptedClientSecret := providerOIDC.ClientSecret()
	clientSecret, err := s.encryptor.Decrypt(encryptedClientSecret.Bytes())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt client secret", err)
	}

	exResult, err := s.oidcProvider.ExchangeCode(ctx, &oidc.ExchangeCodeInput{
		IssureURL:    providerOIDC.IssuerURL(),
		RedirectURI:  authTx.RedirectURI,
		ClientID:     providerOIDC.ClientID(),
		ClientSecret: clientSecret,
		Scopes:       providerOIDC.Scopes(),
		Code:         cmd.Code,
		CodeVerifier: nil,
	})
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "failed to exchange code", err)
	}

	// Find or create user with claims mapping
	usr, err := s.findOrCreateUserWithClaims(ctx, poolEntity, providerEntity.ProviderID(), poolProvider, exResult.Subject, exResult.Claims)
	if err != nil {
		return nil, err
	}

	// Find client
	clientEntity, err := s.clientRepo.FindByClientID(ctx, authTx.ClientID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find client", err)
	}
	if clientEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "client not found", nil)
	}

	// Issue token set
	audiences := clientEntity.Audiences()
	tokenSet, err := s.tokenSetIssuer.IssueTokenSet(ctx, &token.IssueTokenSetInput{
		Issuer:    poolEntity.Issuer(),
		Subject:   usr.Subject(),
		PoolID:    poolEntity.PoolID(),
		ClientID:  clientEntity.ClientID(),
		Audiences: audiences,
		Roles:     usr.Roles(),
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue token set", err)
	}

	// Save refresh session
	sessionData := &session.RefreshSessionData{
		Issuer:     poolEntity.Issuer(),
		Subject:    usr.Subject(),
		PoolID:     poolEntity.PoolID(),
		ProviderID: providerEntity.ProviderID(),
		ClientID:   clientEntity.ClientID(),
		Audience:   audiences,
		Roles:      usr.Roles(),
		IssuedAt:   time.Now(),
	}
	if err := s.refreshTokenStore.Set(ctx, tokenSet.RefreshToken, sessionData); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to save refresh session", err)
	}

	return &CompleteOIDCAuthResult{
		AccessToken:  tokenSet.AccessToken,
		RefreshToken: tokenSet.RefreshToken,
		IDToken:      tokenSet.IDToken,
	}, nil
}

func (s *completeOIDCAuthService) findOrCreateUserWithClaims(
	ctx context.Context,
	poolEntity *pool.Pool,
	providerID provider.ProviderID,
	poolProvider *poolprovider.PoolProvider,
	providerUID appuser.ProviderUID,
	claims map[string]any,
) (*appuser.User, error) {
	// Try to find existing user
	usr, err := s.userRepo.FindByProviderAndProviderUID(ctx, providerID, providerUID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	// If user exists, just return it
	if usr != nil {
		return usr, nil
	}

	// Create new user with claims in a transaction
	var newUser *appuser.User
	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		// Create user
		createResult, err := s.userCreator.CreateUserTx(ctx, tx, &user.CreateUserInput{
			PoolID:      poolEntity.PoolID(),
			ProviderID:  providerID,
			ProviderUID: providerUID,
		})
		if err != nil {
			return err
		}
		newUser = createResult.User

		// Map claims to profile
		if err := s.claimMapper.MapClaimsTx(ctx, tx, &profile.MapClaimsInput{
			Profile:     createResult.Profile,
			Claims:      claims,
			Definitions: poolProvider.ClaimDefinitions(),
		}); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create user with claims", err)
	}

	return newUser, nil
}
