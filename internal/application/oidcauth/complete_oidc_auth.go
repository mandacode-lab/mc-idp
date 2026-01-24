package oidcauth

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	usercomp "github.com/mandacode-com/mandacode-idp/internal/component/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"

	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/auth"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/session"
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
	attrRepo            repo.AttributeRepository
	tokenPolicyRepo     repo.TokenPolicyRepository
	signingKeyRepo      repo.SigningKeyRepository
	txManager           repo.TxManager
	randGen             rand.Generator
	oidcProvider        oidc.OIDCProvider
	userRegComp         *usercomp.UserRegistrationComponent
	encryptor           encrypt.Encryptor
	accessTokenService  token.AccessTokenService
	refreshTokenService token.RefreshTokenService
	refreshTokenStore   session.RefreshTokenStore
}

func NewCompleteOIDCAuthService(
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
	authStore auth.AuthTransactionStore,
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	poolRepo repo.PoolRepository,
	attrRepo repo.AttributeRepository,
	tokenPolicyRepo repo.TokenPolicyRepository,
	signingKeyRepo repo.SigningKeyRepository,
	txManager repo.TxManager,
	randGen rand.Generator,
	oidcProvider oidc.OIDCProvider,
	userRegComp *usercomp.UserRegistrationComponent,
	encryptor encrypt.Encryptor,
	accessTokenService token.AccessTokenService,
	refreshTokenService token.RefreshTokenService,
	refreshTokenStore session.RefreshTokenStore,
) CompleteOIDCAuthService {
	return &completeOIDCAuthService{
		poolProviderRepo:    poolProviderRepo,
		providerRepo:        providerRepo,
		authStore:           authStore,
		userRepo:            userRepo,
		userProviderRepo:    userProviderRepo,
		poolRepo:            poolRepo,
		attrRepo:            attrRepo,
		tokenPolicyRepo:     tokenPolicyRepo,
		signingKeyRepo:      signingKeyRepo,
		txManager:           txManager,
		randGen:             randGen,
		oidcProvider:        oidcProvider,
		userRegComp:         userRegComp,
		encryptor:           encryptor,
		accessTokenService:  accessTokenService,
		refreshTokenService: refreshTokenService,
		refreshTokenStore:   refreshTokenStore,
	}
}

var _ CompleteOIDCAuthService = (*completeOIDCAuthService)(nil)

func (s *completeOIDCAuthService) Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error) {
	// Retrieve auth transaction
	authTx, err := s.authStore.Get(ctx, cmd.State)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to get auth transaction", err)
	}
	if authTx == nil {
		return nil, merr.New(merr.ErrBadRequest, "invalid state", nil)
	}

	// Ensure auth transaction is deleted after processing
	defer func() {
		_ = s.authStore.Delete(ctx, cmd.State)
	}()

	// Validate client ID matches
	if authTx.ClientID != cmd.ClientID {
		return nil, merr.New(merr.ErrBadRequest, "client ID mismatch", nil)
	}

	// Convert public IDs to internal IDs
	pl, err := s.poolRepo.FindByPoolID(ctx, authTx.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if pl == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}
	internalPoolID := pl.InternalID()

	prov, err := s.providerRepo.FindByProviderID(ctx, authTx.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if prov == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}
	internalProviderID := prov.InternalID()

	// Validate provider
	if !prov.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "provider is disabled", nil)
	}
	if !prov.IsOIDC() {
		return nil, merr.New(merr.ErrBadRequest, "provider is not OIDC", nil)
	}

	// Fetch pool provider with attributes for validation
	poolProviderAttrView, err := s.poolProviderRepo.FindByPoolAndProviderWithAttr(ctx, internalPoolID, internalProviderID)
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

	// Exchange code for tokens
	// clientSecret
	encryptedClientSecret := prov.OIDC().ClientSecret()
	clientSecret, err := s.encryptor.Decrypt(encryptedClientSecret)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt client secret", err)
	}
	exInput := &oidc.ExchangeCodeInput{
		IssureURL:    prov.OIDC().IssuerURL(),
		RedirectURI:  authTx.RedirectURI,
		ClientID:     prov.OIDC().ClientID(),
		ClientSecret: clientSecret,
		Scopes:       prov.OIDC().Scopes(),
		Code:         cmd.Code,
		CodeVerifier: authTx.CodeVerifier,
	}
	exResult, err := s.oidcProvider.ExchangeCode(ctx, exInput)
	if err != nil {
		return nil, merr.New(merr.ErrBadRequest, "failed to exchange code", err)
	}

	// Find or create user
	userProvider, err := s.userProviderRepo.FindByProviderIDAndProviderUID(ctx, internalProviderID, userprovider.ProviderUID(exResult.Subject))
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user provider", err)
	}

	var usr *user.User
	// If user provider exists, fetch user
	if userProvider != nil {
		usr, err = s.userRepo.FindByID(ctx, userProvider.UserID())
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
		}
	} else { // Otherwise, register new user
		// Build attribute map using pool provider view with type validation
		attrMap := make(map[attr.AttributeInternalID]user.UserAttribute)
		now := time.Now()

		// Get pool provider domain object to access mappings
		poolProvider, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, internalPoolID, internalProviderID)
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

			// Use internal ID for user attribute
			attrMap[attributeDef.InternalID()] = user.NewUserAttribute(attributeDef.InternalID(), user.AttributeValue(attrValueStr), now, now)
		}

		// Register user within transaction - use public IDs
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
		}) // End user registration transaction
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to register user", err)
		}
	}

	// Find access token policy
	accessPolicyView, err := s.tokenPolicyRepo.FindViewByPoolIDAndType(ctx, authTx.PoolID, tokenpolicy.TokenTypeAccess)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find access token policy", err)
	}
	if accessPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "access token policy not found", nil)
	}
	if accessPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for access token", nil)
	}

	// Decrypt access token signing key
	accessSecret, err := s.encryptor.Decrypt(accessPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt access signing key", err)
	}

	// Convert tokenpolicy.Audience to domain.Audience for claims
	audiences := make([]domain.Audience, len(accessPolicyView.TokenPolicy.Audiences()))
	for i, a := range accessPolicyView.TokenPolicy.Audiences() {
		audiences[i] = domain.Audience(a)
	}

	// Issue access token
	accessTokenClaims := token.AccessTokenClaims{
		Issuer:   pl.Issuer(),
		Subject:  usr.Subject(),
		Audience: audiences,
		ClientID: authTx.ClientID,
		PoolID:   authTx.PoolID,
		Roles:    []user.Role{},
	}
	accessTokenSigningKey := token.SigningKey{
		Algorithm: accessPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    accessSecret,
	}
	accessTokenPolicy := token.TokenPolicy{
		TTL: accessPolicyView.TokenPolicy.Duration(),
	}
	accessToken, err := s.accessTokenService.Issue(accessTokenSigningKey, accessTokenClaims, accessTokenPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue access token", err)
	}

	// Find refresh token policy
	refreshTokenType := tokenpolicy.TokenTypeRefresh
	refreshPolicyView, err := s.tokenPolicyRepo.FindViewByPoolIDAndType(ctx, authTx.PoolID, refreshTokenType)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find refresh token policy", err)
	}
	if refreshPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "refresh token policy not found", nil)
	}
	if refreshPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for refresh token", nil)
	}

	// Decrypt refresh token signing key
	refreshSecret, err := s.encryptor.Decrypt(refreshPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt refresh signing key", err)
	}

	// Issue refresh token
	refreshTokenClaims := token.RefreshTokenClaims{
		Subject: usr.Subject(),
	}
	refreshTokenSigningKey := token.SigningKey{
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    refreshSecret,
	}
	refreshTokenPolicy := token.TokenPolicy{
		TTL: refreshPolicyView.TokenPolicy.Duration(),
	}
	refreshToken, err := s.refreshTokenService.Issue(refreshTokenSigningKey, refreshTokenClaims, refreshTokenPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue refresh token", err)
	}

	// Save refresh session for token refresh
	refreshSessionData := &session.RefreshSessionData{
		Issuer:     pl.Issuer(),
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

	result := &CompleteOIDCAuthResult{
		AccessToken:  accessToken,
		IDToken:      exResult.IDToken,
		RefreshToken: refreshToken,
		User:         *usr,
	}

	return result, nil
}
