package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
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
	lc              *container.Lifecycle
	authRunner      *runner.Runner
	mgmtRunner      *runner.Runner
	authClient      *e2ehttp.Client
	mgmtClient      *e2ehttp.Client
	configPath      string
	mockOAuth2Srv   *http.Server
	oAuth2ServerURL string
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

	// Start mock OAuth2 server after mgmt server is ready
	s.startMockOAuth2Server()

	s.authClient = e2ehttp.NewClient(s.authRunner.BaseURL())
	s.mgmtClient = e2ehttp.NewClient(s.mgmtRunner.BaseURL())
}

func (s *E2ETestSuite) TearDownSuite() {
	if s.mockOAuth2Srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.mockOAuth2Srv.Shutdown(ctx)
	}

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

func (s *E2ETestSuite) startMockOAuth2Server() {
	// Use fixed port 9999 as configured in test_config.yaml
	const port = 9999
	s.oAuth2ServerURL = fmt.Sprintf("http://127.0.0.1:%d", port)

	mux := http.NewServeMux()

	// Token endpoint
	mux.HandleFunc("/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// Verify basic auth or POST body contains client credentials
		// For testing, we just return a mock token response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  fmt.Sprintf("mock_access_token_%d", time.Now().Unix()),
			"refresh_token": fmt.Sprintf("mock_refresh_token_%d", time.Now().Unix()),
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	})

	// UserInfo endpoint
	mux.HandleFunc("/oauth2/userinfo", func(w http.ResponseWriter, r *http.Request) {
		// Verify bearer token
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"sub":  fmt.Sprintf("user_%d", time.Now().Unix()),
			"name": "Mock OAuth User",
		})
	})

	// Authorization endpoint (for testing - just returns a mock auth URL)
	mux.HandleFunc("/oauth2/authorize", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"authorization_url": fmt.Sprintf("%s/oauth2/authorize?response_type=code&client_id=test_client_id&redirect_uri=http://localhost:8081/v1/admin/oauth2/callback&state=test_state", s.oAuth2ServerURL),
		})
	})

	s.mockOAuth2Srv = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", port),
		Handler: mux,
	}

	// Start server in background
	go func() {
		s.T().Logf("Mock OAuth2 server listening on %s", s.mockOAuth2Srv.Addr)
		if err := s.mockOAuth2Srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.T().Logf("Mock OAuth2 server error: %v", err)
		}
	}()

	// Wait for server to be ready - check port is reachable
	for i := 0; i < 50; i++ {
		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			conn.Close()
			s.T().Logf("Mock OAuth2 server started at %s", s.oAuth2ServerURL)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}

	s.T().Fatalf("Mock OAuth2 server did not start in time")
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
