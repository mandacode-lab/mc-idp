package mgmt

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

type MgmtTestSuite struct {
	suite.Suite
	lc         *container.Lifecycle
	mgmtRunner *runner.Runner
	httpClient *http.Client
	configPath string
}

func (s *MgmtTestSuite) SetupSuite() {
	s.lc = container.NewLifecycle()
	s.Require().NoError(s.lc.Start())

	e2econfig.SetTestEnv(s.lc)
	configPath, err := e2econfig.GetConfigPath(s.lc)
	s.Require().NoError(err)
	s.configPath = configPath
	s.T().Logf("Config file created at: %s", configPath)

	s.Require().NoError(s.runMigrations())

	s.mgmtRunner = runner.NewRunner("mgmt", "8081")
	s.mgmtRunner.SetEnv("CONFIG_PATH", configPath)
	s.T().Logf("Building mgmt server...")
	s.Require().NoError(s.mgmtRunner.Build())
	s.T().Logf("Mgmt server built successfully")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	s.T().Logf("Starting mgmt server at %s...", s.mgmtRunner.BaseURL())
	s.Require().NoError(s.mgmtRunner.Start(ctx))
	s.T().Logf("Mgmt server started successfully")

	s.httpClient = http.NewClient(s.mgmtRunner.BaseURL())
}

func (s *MgmtTestSuite) TearDownSuite() {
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

func (s *MgmtTestSuite) runMigrations() error {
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

func TestMgmtTestSuite(t *testing.T) {
	suite.Run(t, new(MgmtTestSuite))
}
