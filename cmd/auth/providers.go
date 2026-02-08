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
	apphandlerjwk "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/jwk"
	apphandleroidcauth "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/oidcauth"
	apphandlertoken "github.com/mandacode-lab/mc-idp/internal/adapter/http/handler/token"
	"github.com/mandacode-lab/mc-idp/internal/adapter/http/router"
	"github.com/mandacode-lab/mc-idp/internal/adapter/jwk"
	appadapterlogger "github.com/mandacode-lab/mc-idp/internal/adapter/logger"
	appadapteroidc "github.com/mandacode-lab/mc-idp/internal/adapter/oidc"
	appersistenceclient "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/client"
	appersistencepoolprovider "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/poolprovider"
	appersistenceprofile "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/profile"
	"github.com/mandacode-lab/mc-idp/internal/adapter/persistence/tokenpolicy"
	appersistencetx "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/tx"
	appersistenceuser "github.com/mandacode-lab/mc-idp/internal/adapter/persistence/user"
	"github.com/mandacode-lab/mc-idp/internal/adapter/rand"
	appadaptersession "github.com/mandacode-lab/mc-idp/internal/adapter/session"
	appadaptertoken "github.com/mandacode-lab/mc-idp/internal/adapter/token"
	appjwk "github.com/mandacode-lab/mc-idp/internal/application/jwk"
	appoidcauth "github.com/mandacode-lab/mc-idp/internal/application/oidcauth"
	apptoken "github.com/mandacode-lab/mc-idp/internal/application/token"
	"github.com/mandacode-lab/mc-idp/internal/component/auth"
	"github.com/mandacode-lab/mc-idp/internal/component/profile"
	appcomponenttoken "github.com/mandacode-lab/mc-idp/internal/component/token"
	"github.com/mandacode-lab/mc-idp/internal/component/user"
	appconfig "github.com/mandacode-lab/mc-idp/internal/config"
	portcrypto "github.com/mandacode-lab/mc-idp/internal/port/crypto"
	portencrypt "github.com/mandacode-lab/mc-idp/internal/port/encrypt"
	portjwk "github.com/mandacode-lab/mc-idp/internal/port/jwk"
	portlogger "github.com/mandacode-lab/mc-idp/internal/port/logger"
	portoidc "github.com/mandacode-lab/mc-idp/internal/port/oidc"
	portrand "github.com/mandacode-lab/mc-idp/internal/port/rand"
	portsession "github.com/mandacode-lab/mc-idp/internal/port/session"
	porttoken "github.com/mandacode-lab/mc-idp/internal/port/token"

	adapterredis "github.com/mandacode-lab/mc-idp/internal/adapter/redis"
)

// Providers lists all dependency providers for fx
var Providers = fx.Options(
	// Config & Logger
	fx.Provide(LoadConfig),
	fx.Provide(NewLogger),

	// Infrastructure
	fx.Provide(NewRefreshTokenStore),
	fx.Provide(NewAuthTransactionStore),
	fx.Provide(NewJWKSetStore),
	fx.Provide(NewEntClient),
	fx.Provide(NewEncryptor),
	fx.Provide(NewRandomGenerator),
	fx.Provide(NewKeyGenerator),

	// Port adapters
	fx.Provide(NewOIDCProvider),
	fx.Provide(NewJWKBuilder),
	fx.Provide(NewJWKParser),
	fx.Provide(NewTokenIssuer),
	fx.Provide(NewTokenVerifier),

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

func NewJWKSetStore(cfg *Config) (portjwk.JWKSetStore, error) {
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

	return jwk.NewRedisJWKSetStore(client, cfg.JWKCache), nil
}

// NewTokenIssuer creates a new token issuer
func NewTokenIssuer() porttoken.TokenIssuer {
	return appadaptertoken.NewIssuer()
}

// NewTokenVerifier creates a new token verifier
func NewTokenVerifier() porttoken.TokenVerifier {
	return appadaptertoken.NewVerifier()
}

func NewRefreshTokenStore(cfg *Config) (portsession.RefreshTokenStore, error) {
	client, err := adapterredis.NewClient(&cfg.AuthSession.Store.Redis)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return appadaptersession.NewRefreshTokenStore(client, cfg.AuthSession), nil
}

func NewAuthTransactionStore(cfg *Config) (portsession.AuthTransactionStore, error) {
	client, err := adapterredis.NewClient(&cfg.UserSession.Store.Redis)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return appadaptersession.NewTransactionStore(client, cfg.UserSession), nil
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
