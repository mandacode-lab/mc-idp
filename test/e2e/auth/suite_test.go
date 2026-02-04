package auth

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mandacode-lab/mc-idp/test"
	e2econfig "github.com/mandacode-lab/mc-idp/test/e2e/config"
	"github.com/mandacode-lab/mc-idp/test/e2e/container"
	"github.com/mandacode-lab/mc-idp/test/e2e/http"
	e2emigration "github.com/mandacode-lab/mc-idp/test/e2e/migration"
	"github.com/mandacode-lab/mc-idp/test/e2e/runner"
)

type AuthTestSuite struct {
	suite.Suite
	lc         *container.Lifecycle
	authRunner *runner.Runner
	httpClient *http.Client
	configPath string
}

func (s *AuthTestSuite) SetupSuite() {
	s.lc = container.NewLifecycle()
	s.Require().NoError(s.lc.Start())

	e2econfig.SetTestEnv(s.lc)
	configPath, err := e2econfig.GetConfigPath(s.lc)
	s.Require().NoError(err)
	s.configPath = configPath
	s.T().Logf("Config file created at: %s", configPath)

	s.Require().NoError(s.runMigrations())

	s.authRunner = runner.NewRunner("auth", "8080")
	s.authRunner.SetEnv("CONFIG_PATH", configPath)
	s.T().Logf("Building auth server...")
	s.Require().NoError(s.authRunner.Build())
	s.T().Logf("Auth server built successfully")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	s.T().Logf("Starting auth server at %s...", s.authRunner.BaseURL())
	s.Require().NoError(s.authRunner.Start(ctx))
	s.T().Logf("Auth server started successfully")

	s.httpClient = http.NewClient(s.authRunner.BaseURL())
}

func (s *AuthTestSuite) TearDownSuite() {
	if s.authRunner != nil {
		_ = s.authRunner.Stop()
		_ = s.authRunner.Cleanup()
	}

	if s.lc != nil {
		_ = s.lc.Stop()
	}

	if s.configPath != "" {
		_ = os.Remove(s.configPath)
	}
}

func (s *AuthTestSuite) runMigrations() error {
	postgres := s.lc.Postgres()
	ctx := context.Background()

	migrationDir := test.GetProjectRoot() + "/ent/migrate/migrations"
	files, err := os.ReadDir(migrationDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() || file.Name()[0] == '.' {
			continue
		}

		if len(file.Name()) < 4 || file.Name()[len(file.Name())-4:] != ".sql" {
			continue
		}

		migrationFile := migrationDir + "/" + file.Name()
		connString := postgres.ConnectionString()

		s.T().Logf("Running migration: %s", file.Name())
		if err := e2emigration.MigrateFromFile(ctx, migrationFile, connString); err != nil {
			return err
		}
	}

	return nil
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(AuthTestSuite))
}
