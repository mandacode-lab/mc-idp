package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/cache"
	clientverifier "github.com/mandacode-com/mandacode-idp/internal/adapter/client_verifier"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/encoder"
	identifyuserhandler "github.com/mandacode-com/mandacode-idp/internal/adapter/handler/identify_user"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/hasher"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/iam"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/jwks"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/kek"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/oauth"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/random"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/repository"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/state"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	infraRedis "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	identifyuserusecase "github.com/mandacode-com/mandacode-idp/internal/usecase/identify_user"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	_ "github.com/lib/pq"
)

type Adapter struct {
	// Database
	db     *sql.DB
	client *ent.Client

	// Cache
	cacheClient redis.UniversalClient
	cacheStore  out.CacheStore

	// Repositories
	userRepo          out.UserRepository
	userQueryRepo     out.UserQueryRepository
	userInfoRepo      out.UserInfoRepository
	userInfoQueryRepo out.UserInfoQueryRepository
	oauthClientRepo   out.OAuthClientRepository
	oauthQueryRepo    out.OAuthClientQueryRepository

	// Services
	hasher         out.Hasher
	byteRandGen    out.ByteRandGen
	stringRandGen  out.StrRandGen
	encoder        out.Encoder
	kekProvider    out.KekProvider
	clientVerifier out.ClientVerifier
	stateService   out.StateService
	txManager      out.TxManager
	iamService     out.IAMService

	// OAuth Providers
	oauthProviders map[vo.Provider]out.OAuthProvider

	// Logger
	logger zerolog.Logger
}

func NewAdapter(config configs.AuthConfig, logger zerolog.Logger) (*Adapter, error) {
	adapter := &Adapter{logger: logger}

	// Initialize database
	if err := adapter.initDatabase(config.Postgres); err != nil {
		return nil, fmt.Errorf("failed to init database: %w", err)
	}

	// Initialize cache
	if err := adapter.initCache(config.Redis); err != nil {
		return nil, fmt.Errorf("failed to init cache: %w", err)
	}

	// Initialize repositories
	adapter.initRepositories()

	// Initialize services
	if err := adapter.initServices(config); err != nil {
		return nil, fmt.Errorf("failed to init services: %w", err)
	}

	// Initialize OAuth providers
	adapter.initOAuthProviders(config)

	return adapter, nil
}

func (a *Adapter) initDatabase(config configs.PostgresConfig) error {
	db, err := sql.Open("postgres", config.DSN())
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", db)))
	a.db = db
	a.client = client

	return nil
}

func (a *Adapter) initCache(config configs.RedisConfig) error {
	ctx := context.Background()
	rdb, err := infraRedis.NewClient(ctx, infraRedis.Config{
		Addr:     config.Addr(),
		Password: config.Password,
		DB:       config.DB,
		Mode:     "standalone",
	})
	if err != nil {
		return fmt.Errorf("failed to create redis client: %w", err)
	}

	cacheStore := cache.NewRedisCacheStore(rdb, out.CacheConfig{
		DefaultExpiration: 15 * time.Minute,
		KeyPrefix:         "idp:",
	})

	a.cacheClient = rdb
	a.cacheStore = cacheStore

	return nil
}

func (a *Adapter) initRepositories() {
	a.userRepo = repository.NewEntUserRepository(a.client)
	a.userQueryRepo = repository.NewEntUserQueryRepository(a.client)
	a.userInfoRepo = repository.NewEntUserInfoRepository(a.client)
	a.userInfoQueryRepo = repository.NewEntUserInfoQueryRepository(a.client)
	a.oauthClientRepo = repository.NewEntOAuthClientRepository(a.client)

	// Cached OAuth client query repository
	a.oauthQueryRepo = repository.NewCachedOAuthClientQueryRepository(
		repository.NewEntOAuthClientQueryRepository(a.client),
		a.cacheStore,
	)

	a.txManager = repository.NewEntTransactionManager(a.client)
}

func (a *Adapter) initServices(config configs.AuthConfig) error {
	a.hasher = hasher.NewBcryptHasher(12)
	a.byteRandGen = random.NewCryptoByteGenerator(32)
	a.stringRandGen = random.NewCryptoStringGenerator(32)
	a.encoder = encoder.NewBase64Encoder()
	a.stateService = state.NewRedisStateService(a.cacheStore)
	a.iamService = iam.NewNoOpIAMService()

	// Initialize SSAM client verifier
	verifier, err := clientverifier.NewHTTPClientVerifier(config.SSAM.URL)
	if err != nil {
		return fmt.Errorf("failed to init client verifier: %w", err)
	}
	a.clientVerifier = verifier

	// Initialize KEK provider
	kekProvider, err := kek.NewAESKekProviderFromHex(config.Kek.KEK)
	if err != nil {
		return fmt.Errorf("failed to create KEK provider: %w", err)
	}
	a.kekProvider = kekProvider

	return nil
}

func (a *Adapter) initOAuthProviders(config configs.AuthConfig) {
	a.oauthProviders = make(map[vo.Provider]out.OAuthProvider)

	httpClient := &http.Client{}

	// Initialize Google OAuth with JWKS provider
	googleJWKS := jwks.NewJWKSProvider(httpClient, config.OAuth.Google.JWKsURL)
	googleProvider := oauth.NewGoogleOAuth(config.OAuth.Google, googleJWKS)
	a.oauthProviders[vo.ProviderGoogle] = googleProvider

	// Initialize Kakao OAuth with JWKS provider
	kakaoJWKS := jwks.NewJWKSProvider(httpClient, config.OAuth.Kakao.JWKsURL)
	kakaoProvider := oauth.NewKakaoOAuth(config.OAuth.Kakao, kakaoJWKS)
	a.oauthProviders[vo.ProviderKakao] = kakaoProvider

	// Initialize Naver OAuth with JWKS provider
	naverJWKS := jwks.NewJWKSProvider(httpClient, config.OAuth.Naver.JWKsURL)
	naverProvider := oauth.NewNaverOAuth(config.OAuth.Naver, naverJWKS)
	a.oauthProviders[vo.ProviderNaver] = naverProvider
}

func (a *Adapter) ProvideIdentifyUserHandler() *identifyuserhandler.Handler {
	usecase := identifyuserusecase.NewUsecase(
		a.oauthProviders,
		a.oauthQueryRepo,
		a.userRepo,
		a.userQueryRepo,
		a.userInfoRepo,
		a.userInfoQueryRepo,
		a.clientVerifier,
		a.txManager,
		a.hasher,
		a.kekProvider,
		a.stateService,
	)

	return identifyuserhandler.NewHandler(usecase)
}

func (a *Adapter) Close() error {
	if a.cacheClient != nil {
		if err := a.cacheClient.Close(); err != nil {
			a.logger.Error().Err(err).Msg("Failed to close cache client")
		}
	}

	if a.client != nil {
		if err := a.client.Close(); err != nil {
			a.logger.Error().Err(err).Msg("Failed to close ent client")
		}
	}

	if a.db != nil {
		if err := a.db.Close(); err != nil {
			a.logger.Error().Err(err).Msg("Failed to close database")
		}
	}

	return nil
}
