package main

import (
	"database/sql"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/mandacode-com/mandacode-idp/ent"
	clientverifier "github.com/mandacode-com/mandacode-idp/internal/adapter/client_verifier"
	userselfmgmthandler "github.com/mandacode-com/mandacode-idp/internal/adapter/handler/user_self_mgmt"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/repository"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	userselfmgmtusecase "github.com/mandacode-com/mandacode-idp/internal/usecase/user_self_mgmt"
	"github.com/rs/zerolog"

	_ "github.com/lib/pq"
)

type Adapter struct {
	// Database
	db     *sql.DB
	client *ent.Client

	// Repositories
	userRepo      out.UserRepository
	userQueryRepo out.UserQueryRepository

	// Services
	clientVerifier out.ClientVerifier
	txManager      out.TxManager

	// Logger
	logger zerolog.Logger
}

func NewAdapter(config configs.UserConfig, logger zerolog.Logger) (*Adapter, error) {
	adapter := &Adapter{logger: logger}

	// Initialize database
	if err := adapter.initDatabase(config.Postgres); err != nil {
		return nil, fmt.Errorf("failed to init database: %w", err)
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

func (a *Adapter) initRepositories() {
	a.userRepo = repository.NewEntUserRepository(a.client)
	a.userQueryRepo = repository.NewEntUserQueryRepository(a.client)
	a.txManager = repository.NewEntTransactionManager(a.client)
}

func (a *Adapter) initServices(config configs.UserConfig) error {
	// Initialize SSAM client verifier
	verifier, err := clientverifier.NewHTTPClientVerifier(config.SSAM.URL)
	if err != nil {
		return fmt.Errorf("failed to init client verifier: %w", err)
	}
	a.clientVerifier = verifier

	return nil
}

func (a *Adapter) ProvideUserSelfMgmtHandler() *userselfmgmthandler.Handler {
	usecase := userselfmgmtusecase.NewUsecase(
		a.userRepo,
		a.userQueryRepo,
		a.clientVerifier,
		a.txManager,
	)

	return userselfmgmthandler.NewHandler(usecase)
}

func (a *Adapter) Close() error {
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
