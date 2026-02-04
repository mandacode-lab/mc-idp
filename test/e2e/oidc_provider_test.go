package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CreateOIDCProviderRequest struct {
	Name         string   `json:"name"`
	IssuerURL    string   `json:"issuer_url"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RedirectURI  string   `json:"redirect_uri"`
	Scopes       []string `json:"scopes"`
}

type CreateOIDCProviderResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type GetOIDCProviderResponse struct {
	IssuerURL   string   `json:"issuer_url"`
	ClientID    string   `json:"client_id"`
	RedirectURI string   `json:"redirect_uri"`
	Scopes      []string `json:"scopes"`
}

type UpdateOIDCProviderRequest struct {
	IssuerURL    *string   `json:"issuer_url,omitempty"`
	ClientID     *string   `json:"client_id,omitempty"`
	ClientSecret *string   `json:"client_secret,omitempty"`
	RedirectURI  *string   `json:"redirect_uri,omitempty"`
	Scopes       *[]string `json:"scopes,omitempty"`
}

type UpdateOIDCProviderResponse struct {
	Message string `json:"message"`
}

type DeleteOIDCProviderResponse struct {
	Message string `json:"message"`
}

func (s *E2ETestSuite) TestOIDCProvider() {
	s.Run("Create OIDC provider", func() {
		req := CreateOIDCProviderRequest{
			Name:         "test-oidc-" + uuid.New().String(),
			IssuerURL:    "https://accounts.google.com",
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURI:  "https://example.com/callback",
			Scopes:       []string{"openid", "profile", "email"},
		}

		resp, err := s.mgmtClient.Post(OIDCProvidersPath, req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusCreated, resp.StatusCode)

		var providerResp CreateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&providerResp)
		s.Require().NoError(err)

		s.Assert().NotEmpty(providerResp.ID)
		s.Assert().Equal(req.Name, providerResp.Name)
		s.Assert().Equal("OIDC", providerResp.Type)
		s.Assert().True(providerResp.Enabled)
		s.Assert().NotEmpty(providerResp.CreatedAt)
		s.Assert().NotEmpty(providerResp.UpdatedAt)
	})

	s.Run("Get OIDC provider", func() {
		providerResp := s.createTestOIDCProvider()

		resp, err := s.mgmtClient.Get(OIDCProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var getProviderResp GetOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&getProviderResp)
		s.Require().NoError(err)

		s.Assert().Equal("https://accounts.google.com", getProviderResp.IssuerURL)
		s.Assert().Equal("test-client-id", getProviderResp.ClientID)
		s.Assert().Equal("https://example.com/callback", getProviderResp.RedirectURI)
		s.Assert().Equal([]string{"openid", "profile", "email"}, getProviderResp.Scopes)
	})

	s.Run("Update OIDC provider", func() {
		providerResp := s.createTestOIDCProvider()

		newIssuer := "https://updated.example.com"
		newClientID := "updated-client-id"
		newRedirectURI := "https://updated.example.com/callback"
		newScopes := []string{"openid", "email"}

		req := UpdateOIDCProviderRequest{
			IssuerURL:   &newIssuer,
			ClientID:    &newClientID,
			RedirectURI: &newRedirectURI,
			Scopes:      &newScopes,
		}

		resp, err := s.mgmtClient.Put(OIDCProviderPath(providerResp.ID), req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp UpdateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)
		s.Assert().Equal("OIDC provider updated", updateResp.Message)

		// Verify the update persisted
		getResp, err := s.mgmtClient.Get(OIDCProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, getResp.StatusCode)

		var getProviderResp GetOIDCProviderResponse
		err = json.NewDecoder(getResp.Body).Decode(&getProviderResp)
		s.Require().NoError(err)

		s.Assert().Equal(newIssuer, getProviderResp.IssuerURL)
		s.Assert().Equal(newClientID, getProviderResp.ClientID)
		s.Assert().Equal(newRedirectURI, getProviderResp.RedirectURI)
		s.Assert().Equal(newScopes, getProviderResp.Scopes)
	})

	s.Run("Update OIDC provider with new client secret", func() {
		providerResp := s.createTestOIDCProvider()

		newSecret := "new-client-secret"
		req := UpdateOIDCProviderRequest{
			ClientSecret: &newSecret,
		}

		resp, err := s.mgmtClient.Put(OIDCProviderPath(providerResp.ID), req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp UpdateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)
		s.Assert().Equal("OIDC provider updated", updateResp.Message)
	})

	s.Run("Delete OIDC provider", func() {
		providerResp := s.createTestOIDCProvider()

		// Delete the provider
		resp, err := s.mgmtClient.Delete(OIDCProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var deleteResp DeleteOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&deleteResp)
		s.Require().NoError(err)
		s.Assert().Equal("OIDC provider deleted", deleteResp.Message)

		// Verify the provider is deleted
		getResp, err := s.mgmtClient.Get(OIDCProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
	})
}

func (s *E2ETestSuite) createTestOIDCProvider() *CreateOIDCProviderResponse {
	req := CreateOIDCProviderRequest{
		Name:         "test-oidc-" + uuid.New().String(),
		IssuerURL:    "https://accounts.google.com",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURI:  "https://example.com/callback",
		Scopes:       []string{"openid", "profile", "email"},
	}

	resp, err := s.mgmtClient.Post(OIDCProvidersPath, req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	var providerResp CreateOIDCProviderResponse
	err = json.NewDecoder(resp.Body).Decode(&providerResp)
	s.Require().NoError(err)

	return &providerResp
}
