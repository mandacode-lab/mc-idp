package main

import (
	"context"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/fx"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/adapter/admin/oauth"
	adminsession "github.com/mandacode-lab/mc-idp/internal/adapter/admin/session"
	"github.com/mandacode-lab/mc-idp/internal/adapter/crypto"
	"github.com/mandacode-lab/mc-idp/internal/adapter/encoder"
	"github.com/mandacode-lab/mc-idp/internal/adapter/encrypt"
	apphandleradminauth "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/adminauth"
	apphandlerclient "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/client"
	apphandlerpool "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/pool"
	apphandlerpoolprovider "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/poolprovider"
	apphandlerprovider "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/provider"
	apphandlersigningkey "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/signingkey"
	apphandlertokenpolicy "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/tokenpolicy"
	apphandleruser "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/user"
	"github.com/mandacode-lab/mc-idp/internal/adapter/http/middleware"
	"github.com/mandacode-lab/mc-idp/internal/adapter/http/router"
	"github.com/mandacode-lab/mc-idp/internal/adapter/jwk"
	appadapterlogger "github.com/mandacode-lab/mc-idp/internal/adapter/logger"
	appadapteroidc "github.com/mandacode-lab/mc-idp/internal/adapter/oidc"
	appersistenceclient "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/client"
	appersistencepool "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/pool"
	appersistencepoolprovider "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/poolprovider"
	appersistenceprovider "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/provider"
	appersistencesigningkey "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/signingkey"
	appersistencetokenpolicy "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/tokenpolicy"
	appersistencetx "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/tx"
	appersistenceuser "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/user"
	"github.com/mandacode-lab/mc-idp/internal/adapter/rand"
	adapterredis "github.com/mandacode-lab/mc-idp/internal/adapter/redis"
	appadaptertoken "github.com/mandacode-lab/mc-idp/internal/adapter/token"
	appadminauth "github.com/mandacode-lab/mc-idp/internal/application/adminauth"
	appclient "github.com/mandacode-lab/mc-idp/internal/application/client"
	apppool "github.com/mandacode-lab/mc-idp/internal/application/pool"
	apppoolprovider "github.com/mandacode-lab/mc-idp/internal/application/poolprovider"
	appprovider "github.com/mandacode-lab/mc-idp/internal/application/provider"
	appsigningkey "github.com/mandacode-lab/mc-idp/internal/application/signingkey"
	apptokenpolicy "github.com/mandacode-lab/mc-idp/internal/application/tokenpolicy"
	appuser "github.com/mandacode-lab/mc-idp/internal/application/user"
	"github.com/mandacode-lab/mc-idp/internal/component/auth"
	"github.com/mandacode-lab/mc-idp/internal/component/profile"
	appcomponenttoken "github.com/mandacode-lab/mc-idp/internal/component/token"
	appcomponentuser "github.com/mandacode-lab/mc-idp/internal/component/user"
	appconfig "github.com/mandacode-lab/mc-idp/internal/config"
	portoauth "github.com/mandacode-lab/mc-idp/internal/port/admin/oauth"
	portadminsession "github.com/mandacode-lab/mc-idp/internal/port/admin/session"
	portencrypt "github.com/mandacode-lab/mc-idp/internal/port/encrypt"
	portjwk "github.com/mandacode-lab/mc-idp/internal/port/jwk"
	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
	portlogger "github.com/mandacode-lab/mc-idp/internal/port/logger"
	portoidc "github.com/mandacode-lab/mc-idp/internal/port/oidc"
	portrand "github.com/mandacode-lab/mc-idp/internal/port/rand"
	porttoken "github.com/mandacode-lab/mc-idp/internal/port/token"
)

// Providers lists all dependency providers for fx
var Providers = fx.Options(
	// Config & Logger
	fx.Provide(LoadConfig),
	fx.Provide(NewLogger),

	// Infrastructure
	fx.Provide(NewJWKCacheStore),
	fx.Provide(NewEntClient),
	fx.Provide(NewEncryptor),
	fx.Provide(NewRandomGenerator),
	fx.Provide(crypto.NewKeyGenerator),
	fx.Provide(crypto.NewSHA256Hasher),
	fx.Provide(encoder.NewHexEncoder),

	// Port adapters
	fx.Provide(NewOIDCProvider),
	fx.Provide(NewJWKBuilder),
	fx.Provide(NewJWKParser),
	fx.Provide(NewTokenIssuer),
	fx.Provide(NewTokenVerifier),

	// Repositories
	fx.Provide(appersistencepool.NewPoolRepository),
	fx.Provide(appersistenceclient.NewClientRepository),
	fx.Provide(appersistenceprovider.NewProviderRepository),
	fx.Provide(appersistencesigningkey.NewSigningKeyRepository),
	fx.Provide(appersistencetokenpolicy.NewTokenPolicyRepository),
	fx.Provide(appersistencepoolprovider.NewPoolProviderRepository),
	fx.Provide(appersistenceuser.NewUserRepository),
	fx.Provide(appersistencetx.NewTxManager),

	// Components
	fx.Provide(auth.NewAuthSessionManagerComponent),
	fx.Provide(appcomponentuser.NewUserCreatorComponent),
	fx.Provide(profile.NewClaimMapperComponent),
	fx.Provide(appcomponenttoken.NewTokenSetIssuerComponent),

	// Application Services - Pool
	fx.Provide(apppool.NewListPoolsService),
	fx.Provide(apppool.NewGetPoolService),
	fx.Provide(apppool.NewCreatePoolService),
	fx.Provide(apppool.NewUpdatePoolService),
	fx.Provide(apppool.NewDeletePoolService),

	// Application Services - Client
	fx.Provide(appclient.NewListClientsService),
	fx.Provide(appclient.NewGetClientService),
	fx.Provide(appclient.NewCreateClientService),
	fx.Provide(appclient.NewUpdateClientService),
	fx.Provide(appclient.NewDeleteClientService),
	fx.Provide(appclient.NewRotateClientSecretService),

	// Application Services - Provider
	fx.Provide(appprovider.NewListProvidersService),
	fx.Provide(appprovider.NewGetProviderService),
	fx.Provide(appprovider.NewCreateProviderService),
	fx.Provide(appprovider.NewUpdateProviderService),
	fx.Provide(appprovider.NewDeleteProviderService),

	// Application Services - SigningKey
	fx.Provide(appsigningkey.NewGetSigningKeyService),
	fx.Provide(appsigningkey.NewCreateSigningKeyService),
	fx.Provide(appsigningkey.NewDeleteSigningKeyService),

	// Application Services - TokenPolicy
	fx.Provide(apptokenpolicy.NewListTokenPoliciesService),
	fx.Provide(apptokenpolicy.NewGetTokenPolicyService),
	fx.Provide(apptokenpolicy.NewCreateTokenPolicyService),
	fx.Provide(apptokenpolicy.NewUpdateTokenPolicyService),
	fx.Provide(apptokenpolicy.NewDeleteTokenPolicyService),

	// Application Services - PoolProvider
	fx.Provide(apppoolprovider.NewAddProviderToPoolService),
	fx.Provide(apppoolprovider.NewUpdatePoolProviderService),
	fx.Provide(apppoolprovider.NewDeleteProviderFromPoolService),
	fx.Provide(apppoolprovider.NewAddClaimDefinitionService),
	fx.Provide(apppoolprovider.NewRemoveClaimDefinitionService),

	// Application Services - User
	fx.Provide(appuser.NewListUsersService),
	fx.Provide(appuser.NewGetUserService),
	fx.Provide(appuser.NewDeleteUserService),

	// Admin Auth Services
	fx.Provide(NewAdminSessionRedisClient),
	fx.Provide(NewOAuth2Service),
	fx.Provide(NewAdminSessionStore),
	fx.Provide(NewInitAdminAuthService),
	fx.Provide(NewCompleteAdminAuthService),
	fx.Provide(NewAdminSessionMiddleware),
	fx.Provide(NewInitAdminAuthHandler),
	fx.Provide(NewCompleteAdminAuthHandler),

	// Handlers
	fx.Provide(apphandlerpool.NewListPoolsHandler),
	fx.Provide(apphandlerpool.NewGetPoolHandler),
	fx.Provide(apphandlerpool.NewCreatePoolHandler),
	fx.Provide(apphandlerpool.NewUpdatePoolHandler),
	fx.Provide(apphandlerpool.NewDeletePoolHandler),

	fx.Provide(apphandlerclient.NewListClientsHandler),
	fx.Provide(apphandlerclient.NewGetClientHandler),
	fx.Provide(apphandlerclient.NewCreateClientHandler),
	fx.Provide(apphandlerclient.NewUpdateClientHandler),
	fx.Provide(apphandlerclient.NewDeleteClientHandler),
	fx.Provide(apphandlerclient.NewRotateClientSecretHandler),

	fx.Provide(apphandlerprovider.NewListProvidersHandler),
	fx.Provide(apphandlerprovider.NewGetProviderHandler),
	fx.Provide(apphandlerprovider.NewCreateProviderHandler),
	fx.Provide(apphandlerprovider.NewUpdateProviderHandler),
	fx.Provide(apphandlerprovider.NewDeleteProviderHandler),

	fx.Provide(apphandlersigningkey.NewGetSigningKeyHandler),
	fx.Provide(apphandlersigningkey.NewListSigningKeysHandler),
	fx.Provide(apphandlersigningkey.NewCreateSigningKeyHandler),
	fx.Provide(apphandlersigningkey.NewDeleteSigningKeyHandler),

	fx.Provide(apphandlertokenpolicy.NewListTokenPoliciesHandler),
	fx.Provide(apphandlertokenpolicy.NewGetTokenPolicyHandler),
	fx.Provide(apphandlertokenpolicy.NewCreateTokenPolicyHandler),
	fx.Provide(apphandlertokenpolicy.NewUpdateTokenPolicyHandler),
	fx.Provide(apphandlertokenpolicy.NewDeleteTokenPolicyHandler),

	fx.Provide(apphandlerpoolprovider.NewAddProviderToPoolHandler),
	fx.Provide(apphandlerpoolprovider.NewUpdatePoolProviderHandler),
	fx.Provide(apphandlerpoolprovider.NewDeleteProviderFromPoolHandler),
	fx.Provide(apphandlerpoolprovider.NewAddClaimDefinitionHandler),
	fx.Provide(apphandlerpoolprovider.NewRemoveClaimDefinitionHandler),

	fx.Provide(apphandleruser.NewListUsersHandler),
	fx.Provide(apphandleruser.NewGetUserHandler),
	fx.Provide(apphandleruser.NewDeleteUserHandler),

	// Router
	fx.Provide(NewMgmtRouterConfig),
)

// NewLogger creates a new logger
func NewLogger(cfg *Config) portlogger.Logger {
	return appadapterlogger.NewZerologLogger(
		appadapterlogger.WithOutput(os.Stderr),
		appadapterlogger.WithLevel(cfg.LogLevel),
		appadapterlogger.WithPretty(true),
	)
}

// NewRedisClient creates a new Redis client
// NewEntClient creates a new Ent client
func NewEntClient(cfg *Config) (*ent.Client, error) {
	client, err := ent.Open("postgres", cfg.DB.Address())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if err := client.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return client, nil
}

// NewEncryptor creates a new encryptor
func NewEncryptor(cfg *Config) (portencrypt.Encryptor, error) {
	switch cfg.Encryptor.Source {
	case appconfig.EncryptorSourceAWS:
		enc, err := encrypt.NewAwsEncryptor(context.Background(), *cfg.Encryptor.AWS)
		if err != nil {
			return nil, fmt.Errorf("failed to create AWS encryptor: %w", err)
		}
		return enc, nil
	case appconfig.EncryptorSourceLocal:
		enc, err := encrypt.NewLocalEncryptor(*cfg.Encryptor.Local)
		if err != nil {
			return nil, fmt.Errorf("failed to create local encryptor: %w", err)
		}
		return enc, nil
	default:
		return nil, fmt.Errorf("unknown encryptor source: %s", cfg.Encryptor.Source)
	}
}

// NewRandomGenerator creates a new random generator
func NewRandomGenerator() portrand.Generator {
	return rand.NewGenerator()
}

// NewOIDCProvider creates a new OIDC provider
func NewOIDCProvider() portoidc.OIDCProvider {
	return appadapteroidc.NewProvider()
}

// NewJWKBuilder creates a new JWK builder
func NewJWKBuilder() portjwk.JWKBuilder {
	return jwk.NewJWKBuilder()
}

// NewJWKParser creates a new JWK parser
func NewJWKParser() portjwk.JWKParser {
	return jwk.NewJWKParser()
}

// NewJWKCacheStore creates a new JWK cache store using JWKCache config
func NewJWKCacheStore(cfg *Config) (portjwk.JWKCacheStore, error) {
	client, err := adapterredis.NewClient(&cfg.JWKCache.Store.Redis)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return jwk.NewJWKCacheStore(client, cfg.JWKCache), nil
}

// NewAdminSessionRedisClient creates a new Redis client for admin sessions
func NewAdminSessionRedisClient(cfg *Config) (portkvstore.KVStoreClient, error) {
	return adapterredis.NewClient(&cfg.AdminSession.Store.Redis)
}

// NewOAuth2Service creates a new OAuth2 service for admin authentication
func NewOAuth2Service(cfg *Config) portoauth.OAuthService {
	return oauth.NewOAuth2Service(&cfg.OAuth2Admin)
}

// NewAdminSessionStore creates a new admin session store
func NewAdminSessionStore(kvClient portkvstore.KVStoreClient, cfg *Config) portadminsession.AdminSessionStore {
	return adminsession.NewAdminSessionStore(kvClient, cfg.AdminSession.TTL, "mc-idp")
}

// NewInitAdminAuthService creates a new InitAdminAuthService
func NewInitAdminAuthService(cfg *Config) appadminauth.InitAdminAuthService {
	return appadminauth.NewInitAdminAuthService(&cfg.OAuth2Admin)
}

// NewCompleteAdminAuthService creates a new CompleteAdminAuthService
func NewCompleteAdminAuthService(
	oauthService portoauth.OAuthService,
	adminSessionStore portadminsession.AdminSessionStore,
	rand portrand.Generator,
	cfg *Config,
) appadminauth.CompleteAdminAuthService {
	return appadminauth.NewCompleteAdminAuthService(oauthService, adminSessionStore, cfg.AdminSession.TTL, rand)
}

// NewInitAdminAuthHandler creates a new InitAdminAuthHandler
func NewInitAdminAuthHandler(svc appadminauth.InitAdminAuthService) *apphandleradminauth.InitAdminAuthHandler {
	return apphandleradminauth.NewInitAdminAuthHandler(svc)
}

// NewAdminSessionMiddleware creates a new admin session middleware
func NewAdminSessionMiddleware(adminSessionStore portadminsession.AdminSessionStore, cfg *Config) *middleware.AdminSessionMiddleware {
	return middleware.NewAdminSessionMiddleware(cfg.AdminSession.Cookie, adminSessionStore)
}

// NewCompleteAdminAuthHandler creates a new CompleteAdminAuthHandler
func NewCompleteAdminAuthHandler(
	svc appadminauth.CompleteAdminAuthService,
	cfg *Config,
) *apphandleradminauth.CompleteAdminAuthHandler {
	return apphandleradminauth.NewCompleteAdminAuthHandler(svc, cfg.AdminSession.Cookie)
}

// NewTokenIssuer creates a new token issuer
func NewTokenIssuer() porttoken.TokenIssuer {
	return appadaptertoken.NewIssuer()
}

// NewTokenVerifier creates a new token verifier
func NewTokenVerifier() porttoken.TokenVerifier {
	return appadaptertoken.NewVerifier()
}

// NewMgmtRouterConfig creates the mgmt router configuration
func NewMgmtRouterConfig(
	// Pool
	listPoolsHandler *apphandlerpool.ListPoolsHandler,
	getPoolHandler *apphandlerpool.GetPoolHandler,
	createPoolHandler *apphandlerpool.CreatePoolHandler,
	updatePoolHandler *apphandlerpool.UpdatePoolHandler,
	deletePoolHandler *apphandlerpool.DeletePoolHandler,

	// Client
	listClientsHandler *apphandlerclient.ListClientsHandler,
	getClientHandler *apphandlerclient.GetClientHandler,
	createClientHandler *apphandlerclient.CreateClientHandler,
	updateClientHandler *apphandlerclient.UpdateClientHandler,
	deleteClientHandler *apphandlerclient.DeleteClientHandler,
	rotateClientSecretHandler *apphandlerclient.RotateClientSecretHandler,

	// Provider
	listProvidersHandler *apphandlerprovider.ListProvidersHandler,
	getProviderHandler *apphandlerprovider.GetProviderHandler,
	createProviderHandler *apphandlerprovider.CreateProviderHandler,
	updateProviderHandler *apphandlerprovider.UpdateProviderHandler,
	deleteProviderHandler *apphandlerprovider.DeleteProviderHandler,

	// SigningKey
	getSigningKeyHandler *apphandlersigningkey.GetSigningKeyHandler,
	listSigningKeysHandler *apphandlersigningkey.ListSigningKeysHandler,
	createSigningKeyHandler *apphandlersigningkey.CreateSigningKeyHandler,
	deleteSigningKeyHandler *apphandlersigningkey.DeleteSigningKeyHandler,

	// TokenPolicy
	listTokenPoliciesHandler *apphandlertokenpolicy.ListTokenPoliciesHandler,
	getTokenPolicyHandler *apphandlertokenpolicy.GetTokenPolicyHandler,
	createTokenPolicyHandler *apphandlertokenpolicy.CreateTokenPolicyHandler,
	updateTokenPolicyHandler *apphandlertokenpolicy.UpdateTokenPolicyHandler,
	deleteTokenPolicyHandler *apphandlertokenpolicy.DeleteTokenPolicyHandler,

	// PoolProvider
	addProviderToPoolHandler *apphandlerpoolprovider.AddProviderToPoolHandler,
	updatePoolProviderHandler *apphandlerpoolprovider.UpdatePoolProviderHandler,
	deleteProviderFromPoolHandler *apphandlerpoolprovider.DeleteProviderFromPoolHandler,
	addClaimDefinitionHandler *apphandlerpoolprovider.AddClaimDefinitionHandler,
	removeClaimDefinitionHandler *apphandlerpoolprovider.RemoveClaimDefinitionHandler,

	// User
	listUsersHandler *apphandleruser.ListUsersHandler,
	getUserHandler *apphandleruser.GetUserHandler,
	deleteUserHandler *apphandleruser.DeleteUserHandler,

	// AdminAuth
	initAdminAuthHandler *apphandleradminauth.InitAdminAuthHandler,
	completeAdminAuthHandler *apphandleradminauth.CompleteAdminAuthHandler,

	// Middleware
	adminSessionMW *middleware.AdminSessionMiddleware,
) *router.MgmtRouterConfig {
	return &router.MgmtRouterConfig{
		// Pool
		ListPools:  listPoolsHandler,
		GetPool:    getPoolHandler,
		CreatePool: createPoolHandler,
		UpdatePool: updatePoolHandler,
		DeletePool: deletePoolHandler,

		// Client
		ListClients:        listClientsHandler,
		GetClient:          getClientHandler,
		CreateClient:       createClientHandler,
		UpdateClient:       updateClientHandler,
		DeleteClient:       deleteClientHandler,
		RotateClientSecret: rotateClientSecretHandler,

		// Provider
		ListProviders:  listProvidersHandler,
		GetProvider:    getProviderHandler,
		CreateProvider: createProviderHandler,
		UpdateProvider: updateProviderHandler,
		DeleteProvider: deleteProviderHandler,

		// SigningKey
		GetSigningKey:    getSigningKeyHandler,
		ListSigningKeys:  listSigningKeysHandler,
		CreateSigningKey: createSigningKeyHandler,
		DeleteSigningKey: deleteSigningKeyHandler,

		// TokenPolicy
		ListTokenPolicies: listTokenPoliciesHandler,
		GetTokenPolicy:    getTokenPolicyHandler,
		CreateTokenPolicy: createTokenPolicyHandler,
		UpdateTokenPolicy: updateTokenPolicyHandler,
		DeleteTokenPolicy: deleteTokenPolicyHandler,

		// PoolProvider
		AddProviderToPool:      addProviderToPoolHandler,
		UpdatePoolProvider:     updatePoolProviderHandler,
		DeleteProviderFromPool: deleteProviderFromPoolHandler,
		AddClaimDefinition:     addClaimDefinitionHandler,
		RemoveClaimDefinition:  removeClaimDefinitionHandler,

		// User
		ListUsers:  listUsersHandler,
		GetUser:    getUserHandler,
		DeleteUser: deleteUserHandler,

		// AdminAuth
		InitAdminAuth:     initAdminAuthHandler,
		CompleteAdminAuth: completeAdminAuthHandler,

		// Middleware
		AdminSessionMW: adminSessionMW,
	}
}
