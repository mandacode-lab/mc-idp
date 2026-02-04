package auth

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

// AuthTestSuite is the e2e test suite for auth service
type AuthTestSuite struct {
	suite.Suite
	lc         *container.Lifecycle
	authRunner *runner.Runner
	httpClient *http.Client
	configPath string
}

// SetupSuite starts containers, runs migrations, and starts the server
func (s *AuthTestSuite) SetupSuite() {
	// Start containers
	s.lc = container.NewLifecycle()
	s.Require().NoError(s.lc.Start())

	// Set environment variables and create config
	e2econfig.SetTestEnv(s.lc)
	configPath, err := e2econfig.GetConfigPath(s.lc)
	s.Require().NoError(err)
	s.configPath = configPath
	s.T().Logf("Config file created at: %s", configPath)

	// Run migrations
	s.Require().NoError(s.runMigrations())

	// Build and start auth server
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

	// Create HTTP client
	s.httpClient = http.NewClient(s.authRunner.BaseURL())
}

// TearDownSuite stops the server and containers
func (s *AuthTestSuite) TearDownSuite() {
	if s.authRunner != nil {
		_ = s.authRunner.Stop()
		_ = s.authRunner.Cleanup()
	}

	if s.lc != nil {
		_ = s.lc.Stop()
	}

	// Clean up config file
	if s.configPath != "" {
		_ = os.Remove(s.configPath)
	}
}

// runMigrations runs database migrations using the actual SQL files
func (s *AuthTestSuite) runMigrations() error {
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

// TestAuthTestSuite runs the test suite
func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(AuthTestSuite))
}

// TestHealthCheck tests the health check endpoint
func (s *AuthTestSuite) TestHealthCheck() {
	resp, err := s.httpClient.Get("/health", nil)
	s.NoError(err)
	s.Equal(200, resp.StatusCode)
}
