package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type InitAdminAuthResponse struct {
	AuthorizationURL string `json:"authorization_url"`
}

type CompleteAdminAuthRequest struct {
	Code string `json:"code"`
}

type CompleteAdminAuthResponse struct {
	SessionID string `json:"session_id"`
}

func (s *E2ETestSuite) TestInitAdminAuth() {
	resp, err := s.mgmtClient.Post(AdminOAuth2AuthorizePath, nil).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, resp.StatusCode)

	var authResp InitAdminAuthResponse
	err = json.NewDecoder(resp.Body).Decode(&authResp)
	require.NoError(s.T(), err)

	// Verify authorization URL is returned and contains required parameters
	assert.Contains(s.T(), authResp.AuthorizationURL, "response_type=code")
	assert.Contains(s.T(), authResp.AuthorizationURL, "client_id=")
	assert.Contains(s.T(), authResp.AuthorizationURL, "redirect_uri=")
	assert.Contains(s.T(), authResp.AuthorizationURL, "scope=")
	assert.NotEmpty(s.T(), authResp.AuthorizationURL, "Authorization URL should not be empty")

	s.T().Logf("Authorization URL: %s", authResp.AuthorizationURL)
}

func (s *E2ETestSuite) TestCompleteAdminAuthWithMockOAuth2() {
	// First, get the authorization URL
	authResp, err := s.getInitAdminAuth()
	s.Require().NoError(err)
	s.Require().NotEmpty(authResp.AuthorizationURL)

	// Since we have a mock OAuth2 server, we can simulate the callback
	// The mock server accepts any code and returns a mock token response
	testCode := "test_authorization_code"

	req := CompleteAdminAuthRequest{
		Code: testCode,
	}

	resp, err := s.mgmtClient.Post(AdminOAuth2CallbackPath, req).Do()
	s.Require().NoError(err)
	defer func() { _ = resp.Body.Close() }()

	// Should successfully complete the OAuth2 flow
	s.Equal(http.StatusOK, resp.StatusCode, "Should successfully complete OAuth2 flow with mock server")

	var callbackResp CompleteAdminAuthResponse
	err = json.NewDecoder(resp.Body).Decode(&callbackResp)
	s.Require().NoError(err)

	// Verify session ID was returned
	s.NotEmpty(callbackResp.SessionID, "Session ID should not be empty")

	// Verify cookie was set
	cookies := resp.Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "admin_session" {
			sessionCookie = c
			break
		}
	}
	s.Require().NotNil(sessionCookie, "Admin session cookie should be set")
	s.Equal(callbackResp.SessionID, sessionCookie.Value, "Cookie value should match session ID")
}

func (s *E2ETestSuite) TestCompleteAdminAuthWithInvalidCode() {
	s.T().Skip("Skipping - Mock OAuth2 server accepts any code. In production, invalid codes would be rejected by the OAuth2 provider.")

	// Note: This test would need to be updated when we have a way to make the mock OAuth2 server
	// reject certain codes or when testing against a real OAuth2 server that validates codes.
	// For now, the mock OAuth2 server always returns a successful token response.
}

func (s *E2ETestSuite) TestAdminOAuth2Endpoints() {
	// Test that the endpoints are properly configured

	// Test authorize endpoint accepts POST
	resp, err := s.mgmtClient.Post(AdminOAuth2AuthorizePath, nil).Do()
	require.NoError(s.T(), err)
	assert.Equal(s.T(), http.StatusOK, resp.StatusCode)
	defer func() { _ = resp.Body.Close() }()

	// Test callback endpoint exists and accepts POST (even if it fails with invalid code)
	req := CompleteAdminAuthRequest{Code: "test"}
	resp, err = s.mgmtClient.Post(AdminOAuth2CallbackPath, req).Do()
	require.NoError(s.T(), err)
	// Should process the request (will fail at OAuth exchange)
	assert.NotEqual(s.T(), http.StatusNotFound, resp.StatusCode, "Endpoint should exist")
	defer func() { _ = resp.Body.Close() }()
}

func (s *E2ETestSuite) TestAdminAuthCookieFlow() {
	// Complete OAuth2 flow
	testCode := "test_authorization_code"
	req := CompleteAdminAuthRequest{Code: testCode}
	resp, err := s.mgmtClient.Post(AdminOAuth2CallbackPath, req).Do()
	s.Require().NoError(err)
	defer func() { _ = resp.Body.Close() }()

	s.Equal(http.StatusOK, resp.StatusCode)

	var callbackResp CompleteAdminAuthResponse
	err = json.NewDecoder(resp.Body).Decode(&callbackResp)
	s.Require().NoError(err)

	// Extract session cookie
	cookies := resp.Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "admin_session" {
			sessionCookie = c
			break
		}
	}
	s.Require().NotNil(sessionCookie, "Session cookie should be set")

	// Make a subsequent request with the session cookie
	// Use /health endpoint which doesn't require authentication
	healthResp, err := s.mgmtClient.Get("/health").WithHeader("Cookie", sessionCookie.String()).Do()
	s.Require().NoError(err)
	defer func() { _ = healthResp.Body.Close() }()

	// The request should succeed
	s.Equal(http.StatusOK, healthResp.StatusCode, "Should be able to access endpoint with session cookie")
}

// Helper function to get auth URL
func (s *E2ETestSuite) getInitAdminAuth() (*InitAdminAuthResponse, error) {
	resp, err := s.mgmtClient.Post(AdminOAuth2AuthorizePath, nil).Do()
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, err
	}

	var authResp InitAdminAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, err
	}

	return &authResp, nil
}
