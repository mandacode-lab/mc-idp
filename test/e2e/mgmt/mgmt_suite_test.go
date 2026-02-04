package mgmt

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	e2econfig "github.com/mandacode-lab/mc-idp/test/e2e/config"
	"github.com/mandacode-lab/mc-idp/test/e2e/container"
	"github.com/mandacode-lab/mc-idp/test/e2e/http"
	e2emigration "github.com/mandacode-lab/mc-idp/test/e2e/migration"
	"github.com/mandacode-lab/mc-idp/test/e2e/runner"
)

// MgmtTestSuite is the e2e test suite for mgmt service
type MgmtTestSuite struct {
	suite.Suite
	lc            *container.Lifecycle
	mgmtRunner    *runner.Runner
	httpClient    *http.Client
	migrationFile string
}

// SetupSuite starts containers, runs migrations, and starts the server
func (s *MgmtTestSuite) SetupSuite() {
	// Start containers
	s.lc = container.NewLifecycle()
	s.Require().NoError(s.lc.Start())

	// Set environment variables and create config
	e2econfig.SetTestEnv(s.lc)
	configPath, err := e2econfig.GetConfigPath(s.lc)
	s.Require().NoError(err)

	// Run migrations
	s.Require().NoError(s.runMigrations())

	// Build and start mgmt server
	s.mgmtRunner = runner.NewRunner("mgmt", "8081")
	s.mgmtRunner.SetEnv("CONFIG_PATH", configPath)
	s.Require().NoError(s.mgmtRunner.Build())

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	s.Require().NoError(s.mgmtRunner.Start(ctx))

	// Create HTTP client
	s.httpClient = http.NewClient(s.mgmtRunner.BaseURL())
}

// TearDownSuite stops the server and containers
func (s *MgmtTestSuite) TearDownSuite() {
	if s.mgmtRunner != nil {
		_ = s.mgmtRunner.Stop()
		_ = s.mgmtRunner.Cleanup()
	}

	if s.lc != nil {
		_ = s.lc.Stop()
	}
}

// runMigrations runs database migrations using the actual SQL files
func (s *MgmtTestSuite) runMigrations() error {
	postgres := s.lc.Postgres()
	ctx := context.Background()

	// Find migration file
	migrationDir := getProjectRoot() + "/ent/migrate/migrations"
	files, err := os.ReadDir(migrationDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.Name()[0] == '.' || !file.IsDir() {
			continue
		}

		migrationFile := migrationDir + "/" + file.Name()
		s.migrationFile = migrationFile

		connString := postgres.ConnectionString()
		return e2emigration.MigrateFromFile(ctx, migrationFile, connString)
	}

	return nil
}

// getProjectRoot finds the project root directory
func getProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(dir + "/go.mod"); err == nil {
			return dir
		}
		parent := dir[:max(len(dir)-1, 0)]
		idx := len(parent) - 1
		for idx >= 0 && parent[idx] != '/' {
			idx--
		}
		if idx < 0 {
			break
		}
		dir = parent[:idx]
		if dir == parent {
			break
		}
	}
	return "."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// TestMgmtTestSuite runs the test suite
func TestMgmtTestSuite(t *testing.T) {
	suite.Run(t, new(MgmtTestSuite))
}

// TestHealthCheck tests the health check endpoint
func (s *MgmtTestSuite) TestHealthCheck() {
	resp, err := s.httpClient.Get("/health", nil)
	s.NoError(err)
	s.Equal(200, resp.StatusCode)
}
