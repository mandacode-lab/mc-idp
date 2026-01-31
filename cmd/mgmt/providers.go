package main

import (
	"context"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/fx"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/adapter/crypto"
	"github.com/mandacode-lab/mc-idp/internal/adapter/encrypt"
	apphandlerclient "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/client"
	apphandleroidc "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/oidc"
	apphandlerpool "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/pool"
	apphandlerpoolprovider "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/poolprovider"
	apphandlerprovider "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/provider"
	apphandlersigningkey "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/signingkey"
	apphandlertokenpolicy "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/tokenpolicy"
	apphandleruser "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/user"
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
	appadaptertoken "github.com/mandacode-lab/mc-idp/internal/adapter/token"
	appclient "github.com/mandacode-lab/mc-idp/internal/application/client"
	appoidc "github.com/mandacode-lab/mc-idp/internal/application/oidc"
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
	portcrypto "github.com/mandacode-lab/mc-idp/internal/port/crypto"
	portencrypt "github.com/mandacode-lab/mc-idp/internal/port/encrypt"
	portjwk "github.com/mandacode-lab/mc-idp/internal/port/jwk"
	portlogger "github.com/mandacode-lab/mc-idp/internal/port/logger"
	portoidc "github.com/mandacode-lab/mc-idp/internal/port/oidc"
	portrand "github.com/mandacode-lab/mc-idp/internal/port/rand"
	porttoken "github.com/mandacode-lab/mc-idp/internal/port/token"
	"github.com/redis/go-redis/v9"
)

// Providers lists all dependency providers for fx
var Providers = fx.Options(
	// Config & Logger
	fx.Provide(LoadConfig),
	fx.Provide(NewLogger),

	// Infrastructure
	fx.Provide(NewRedisClient),
	fx.Provide(NewEntClient),
	fx.Provide(NewEncryptor),
	fx.Provide(NewRandomGenerator),
	fx.Provide(NewKeyGenerator),

	// Port adapters
	fx.Provide(NewOIDCProvider),
	fx.Provide(NewJWKBuilder),
	fx.Provide(NewJWKParser),
	fx.Provide(NewJWKSetStore),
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
	fx.Provide(appprovider.NewUpdateProviderService),
	fx.Provide(appprovider.NewDeleteProviderService),

	// Application Services - OIDC
	fx.Provide(appoidc.NewCreateOIDCProviderService),
	fx.Provide(appoidc.NewGetOIDCProviderService),
	fx.Provide(appoidc.NewUpdateOIDCProviderService),
	fx.Provide(appoidc.NewDeleteOIDCProviderService),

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
	fx.Provide(apphandlerprovider.NewUpdateProviderHandler),
	fx.Provide(apphandlerprovider.NewDeleteProviderHandler),

	fx.Provide(apphandleroidc.NewCreateOIDCProviderHandler),
	fx.Provide(apphandleroidc.NewGetOIDCProviderHandler),
	fx.Provide(apphandleroidc.NewUpdateOIDCProviderHandler),
	fx.Provide(apphandleroidc.NewDeleteOIDCProviderHandler),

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
func NewRedisClient(cfg *Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.TxSession.Store.Redis.Address(),
		Password: cfg.TxSession.Store.Redis.Password,
		DB:       cfg.TxSession.Store.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return rdb, nil
}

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
func NewEncryptor(cfg *Config, logger portlogger.Logger) (portencrypt.Encryptor, error) {
	switch cfg.Encryptor.Source {
	case appconfig.EncryptorSourceAWS:
		logger.Info("Using AWS Secrets Manager for encryption key")
		enc, err := encrypt.NewAwsEncryptor(context.Background(), *cfg.Encryptor.AWS)
		if err != nil {
			return nil, fmt.Errorf("failed to create AWS encryptor: %w", err)
		}
		return enc, nil
	case appconfig.EncryptorSourceLocal:
		logger.Info("Using local encryption key")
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

// NewKeyGenerator creates a new key generator
func NewKeyGenerator() portcrypto.KeyGenerator {
	return crypto.NewKeyGenerator()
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

// NewJWKSetStore creates a new JWK set store
func NewJWKSetStore(client *redis.Client, cfg *Config) portjwk.JWKSetStore {
	return jwk.NewRedisJWKSetStore(client, cfg.JWK)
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
	updateProviderHandler *apphandlerprovider.UpdateProviderHandler,
	deleteProviderHandler *apphandlerprovider.DeleteProviderHandler,

	// OIDC
	createOIDCProviderHandler *apphandleroidc.CreateOIDCProviderHandler,
	getOIDCProviderHandler *apphandleroidc.GetOIDCProviderHandler,
	updateOIDCProviderHandler *apphandleroidc.UpdateOIDCProviderHandler,
	deleteOIDCProviderHandler *apphandleroidc.DeleteOIDCProviderHandler,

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
		UpdateProvider: updateProviderHandler,
		DeleteProvider: deleteProviderHandler,

		// OIDC
		CreateOIDCProvider: createOIDCProviderHandler,
		GetOIDCProvider:    getOIDCProviderHandler,
		UpdateOIDCProvider: updateOIDCProviderHandler,
		DeleteOIDCProvider: deleteOIDCProviderHandler,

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
	}
}
