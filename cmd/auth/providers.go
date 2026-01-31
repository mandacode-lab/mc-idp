package main

import (
	"context"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"go.uber.org/fx"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/crypto"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/encrypt"
	apphandlerjwk "github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/jwk"
	apphandleroidcauth "github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/oidcauth"
	apphandlertoken "github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/token"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/router"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/jwk"
	appadapterlogger "github.com/mandacode-com/mandacode-idp/internal/adapter/logger"
	appadapteroidc "github.com/mandacode-com/mandacode-idp/internal/adapter/oidc"
	appersistenceclient "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/client"
	appersistencepoolprovider "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/poolprovider"
	appersistenceprofile "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/profile"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tokenpolicy"
	appersistencetx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	appersistenceuser "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/user"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/rand"
	appadaptersession "github.com/mandacode-com/mandacode-idp/internal/adapter/session"
	appadaptertoken "github.com/mandacode-com/mandacode-idp/internal/adapter/token"
	appjwk "github.com/mandacode-com/mandacode-idp/internal/application/jwk"
	appoidcauth "github.com/mandacode-com/mandacode-idp/internal/application/oidcauth"
	apptoken "github.com/mandacode-com/mandacode-idp/internal/application/token"
	"github.com/mandacode-com/mandacode-idp/internal/component/auth"
	"github.com/mandacode-com/mandacode-idp/internal/component/profile"
	appcomponenttoken "github.com/mandacode-com/mandacode-idp/internal/component/token"
	"github.com/mandacode-com/mandacode-idp/internal/component/user"
	appconfig "github.com/mandacode-com/mandacode-idp/internal/config"
	redisinfra "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	portcrypto "github.com/mandacode-com/mandacode-idp/internal/port/crypto"
	portencrypt "github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	portjwk "github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	portlogger "github.com/mandacode-com/mandacode-idp/internal/port/logger"
	portoidc "github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	portrand "github.com/mandacode-com/mandacode-idp/internal/port/rand"
	portsession "github.com/mandacode-com/mandacode-idp/internal/port/session"
	porttoken "github.com/mandacode-com/mandacode-idp/internal/port/token"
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
	fx.Provide(NewRefreshTokenStore),
	fx.Provide(NewAuthTransactionStore),

	// Repositories
	fx.Provide(tokenpolicy.NewTokenPolicyRepository),
	fx.Provide(appersistenceuser.NewUserRepository),
	fx.Provide(appersistenceprofile.NewProfileRepository),
	fx.Provide(appersistencepoolprovider.NewPoolProviderRepository),
	fx.Provide(appersistenceclient.NewClientRepository),
	fx.Provide(appersistencetx.NewTxManager),

	// Components
	fx.Provide(auth.NewAuthSessionManagerComponent),
	fx.Provide(user.NewUserCreatorComponent),
	fx.Provide(profile.NewClaimMapperComponent),
	fx.Provide(appcomponenttoken.NewTokenSetIssuerComponent),

	// Application Services
	fx.Provide(appjwk.NewGetJWKSetService),
	fx.Provide(appoidcauth.NewInitOIDCAuthService),
	fx.Provide(appoidcauth.NewCompleteOIDCAuthService),
	fx.Provide(apptoken.NewRefreshTokenService),

	// Handlers
	fx.Provide(apphandlertoken.NewRefreshTokenHandler),
	fx.Provide(apphandleroidcauth.NewInitOIDCAuthHandler),
	fx.Provide(apphandleroidcauth.NewCompleteOIDCAuthHandler),
	fx.Provide(apphandlerjwk.NewGetJWKSetHandler),

	// Router
	fx.Provide(NewAuthRouterConfig),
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
func NewRedisClient(cfg *Config) *redisinfra.Client {
	return redisinfra.NewClient(cfg.RefreshSession.Store.Redis)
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
func NewJWKSetStore(client *redisinfra.Client, cfg *Config) portjwk.JWKSetStore {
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

// NewRefreshTokenStore creates a new refresh token store
func NewRefreshTokenStore(cfg *Config, client *redisinfra.Client) portsession.RefreshTokenStore {
	return appadaptersession.NewRefreshTokenStore(client, cfg.RefreshSession)
}

// NewAuthTransactionStore creates a new auth transaction store
func NewAuthTransactionStore(cfg *Config, client *redisinfra.Client) portsession.AuthTransactionStore {
	return appadaptersession.NewTransactionStore(client, cfg.TxSession)
}

// NewAuthRouterConfig creates the auth router configuration
func NewAuthRouterConfig(
	refreshTokenHandler *apphandlertoken.RefreshTokenHandler,
	initOIDCAuthHandler *apphandleroidcauth.InitOIDCAuthHandler,
	completeOIDCAuthHandler *apphandleroidcauth.CompleteOIDCAuthHandler,
	jwkSetHandler *apphandlerjwk.GetJWKSetHandler,
) *router.AuthRouterConfig {
	return &router.AuthRouterConfig{
		RefreshToken:     refreshTokenHandler,
		InitOIDCAuth:     initOIDCAuthHandler,
		CompleteOIDCAuth: completeOIDCAuthHandler,
		GetJWKSet:        jwkSetHandler,
	}
}
