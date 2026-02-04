package e2e

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mandacode-lab/mc-idp/test"
	e2econfig "github.com/mandacode-lab/mc-idp/test/e2e/config"
	"github.com/mandacode-lab/mc-idp/test/e2e/container"
	e2ehttp "github.com/mandacode-lab/mc-idp/test/e2e/http"
	e2emigration "github.com/mandacode-lab/mc-idp/test/e2e/migration"
	"github.com/mandacode-lab/mc-idp/test/e2e/runner"
)

type E2ETestSuite struct {
	suite.Suite
	lc         *container.Lifecycle
	authRunner *runner.Runner
	mgmtRunner *runner.Runner
	authClient *e2ehttp.Client
	mgmtClient *e2ehttp.Client
	configPath string
}

func (s *E2ETestSuite) SetupSuite() {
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

	s.mgmtRunner = runner.NewRunner("mgmt", "8081")
	s.mgmtRunner.SetEnv("CONFIG_PATH", configPath)
	s.T().Logf("Building mgmt server...")
	s.Require().NoError(s.mgmtRunner.Build())
	s.T().Logf("Mgmt server built successfully")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	s.T().Logf("Starting auth server at %s...", s.authRunner.BaseURL())
	s.Require().NoError(s.authRunner.Start(ctx))
	s.T().Logf("Auth server started successfully")

	s.T().Logf("Starting mgmt server at %s...", s.mgmtRunner.BaseURL())
	s.Require().NoError(s.mgmtRunner.Start(ctx))
	s.T().Logf("Mgmt server started successfully")

	s.authClient = e2ehttp.NewClient(s.authRunner.BaseURL())
	s.mgmtClient = e2ehttp.NewClient(s.mgmtRunner.BaseURL())
}

func (s *E2ETestSuite) TearDownSuite() {
	if s.authRunner != nil {
		_ = s.authRunner.Stop()
		_ = s.authRunner.Cleanup()
	}

	if s.mgmtRunner != nil {
		_ = s.mgmtRunner.Stop()
		_ = s.mgmtRunner.Cleanup()
	}

	if s.lc != nil {
		_ = s.lc.Stop()
	}

	if s.configPath != "" {
		_ = os.Remove(s.configPath)
	}
}

func (s *E2ETestSuite) runMigrations() error {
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

func TestE2ETestSuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}
