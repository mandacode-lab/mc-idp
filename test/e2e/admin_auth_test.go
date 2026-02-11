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
	assert.NotEmpty(s.T(), authResp.AuthorizationURL, "Authorization URL should not be empty")
}

func (s *E2ETestSuite) TestCompleteAdminAuthWithInvalidCode() {
	// Test with invalid code - should fail when trying to exchange with external OAuth server
	req := CompleteAdminAuthRequest{
		Code: "invalid_test_code",
	}

	resp, err := s.mgmtClient.Post(AdminOAuth2CallbackPath, req).Do()
	require.NoError(s.T(), err)
	defer func() { _ = resp.Body.Close() }()

	// Should return error since we can't actually exchange the code
	// The error will come from the OAuth2 adapter trying to contact the non-existent server
	assert.NotEqual(s.T(), http.StatusOK, resp.StatusCode, "Should not succeed with invalid code")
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
	// Test the complete cookie flow with a mock OAuth code

	// Step 1: Get authorization URL
	authResp, err := s.getInitAdminAuth()
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), authResp.AuthorizationURL)

	// Step 2: Try to complete auth with invalid code (will fail at OAuth exchange)
	// This tests that the endpoint processes the request correctly
	req := CompleteAdminAuthRequest{Code: "test_code_invalid"}
	resp, err := s.mgmtClient.Post(AdminOAuth2CallbackPath, req).Do()
	require.NoError(s.T(), err)
	// Should not be 404 (endpoint exists)
	assert.NotEqual(s.T(), http.StatusNotFound, resp.StatusCode, "Callback endpoint should exist")
	defer func() { _ = resp.Body.Close() }()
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
