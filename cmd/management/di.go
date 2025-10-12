package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/cache"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/encoder"
	oauthclientmgmthandler "github.com/mandacode-com/mandacode-idp/internal/adapter/handler/oauth_client_mgmt"
	usermgmthandler "github.com/mandacode-com/mandacode-idp/internal/adapter/handler/user_mgmt"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/hasher"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/iam"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/kek"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/random"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/repository"
	infraRedis "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	oauthclientmgmtusecase "github.com/mandacode-com/mandacode-idp/internal/usecase/oauth_mgmt"
	usermgmtusecase "github.com/mandacode-com/mandacode-idp/internal/usecase/user_mgmt"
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
	hasher        out.Hasher
	byteRandGen   out.ByteRandGen
	stringRandGen out.StrRandGen
	encoder       out.Encoder
	kekProvider   out.KekProvider
	txManager     out.TxManager
	iamService    out.IAMService

	// Logger
	logger zerolog.Logger
}

func NewAdapter(config configs.ManagementConfig, logger zerolog.Logger) (*Adapter, error) {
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

func (a *Adapter) initServices(config configs.ManagementConfig) error {
	a.hasher = hasher.NewBcryptHasher(12)
	a.byteRandGen = random.NewCryptoByteGenerator(32)
	a.stringRandGen = random.NewCryptoStringGenerator(32)
	a.encoder = encoder.NewBase64Encoder()
	a.iamService = iam.NewNoOpIAMService()

	// Initialize KEK provider
	kekProvider, err := kek.NewAESKekProviderFromHex(config.Kek.KEK)
	if err != nil {
		return fmt.Errorf("failed to create KEK provider: %w", err)
	}
	a.kekProvider = kekProvider

	return nil
}

func (a *Adapter) ProvideUserMgmtHandler() *usermgmthandler.Handler {
	usecase := usermgmtusecase.NewUsecase(
		a.userRepo,
		a.userQueryRepo,
		a.userInfoRepo,
		a.userInfoQueryRepo,
		a.txManager,
	)

	return usermgmthandler.NewHandler(usecase)
}

func (a *Adapter) ProvideOAuthClientMgmtHandler() *oauthclientmgmthandler.Handler {
	usecase := oauthclientmgmtusecase.NewUsecase(
		a.oauthClientRepo,
		a.oauthQueryRepo,
		a.txManager,
		a.hasher,
		a.kekProvider,
	)

	return oauthclientmgmthandler.NewHandler(usecase)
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
