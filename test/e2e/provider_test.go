package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CreateOIDCProviderRequest struct {
	Name    string                    `json:"name"`
	Type    string                    `json:"type"`
	Enabled bool                      `json:"enabled"`
	OIDC    *CreateOIDCProviderConfig `json:"oidc,omitempty"`
}

type CreateOIDCProviderConfig struct {
	IssuerURL    string   `json:"issuer_url"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RedirectURI  string   `json:"redirect_uri"`
	Scopes       []string `json:"scopes"`
}

type CreateOIDCProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type OIDCProviderView struct {
	IssuerURL   string   `json:"issuer_url,omitempty"`
	ClientID    string   `json:"client_id,omitempty"`
	RedirectURI string   `json:"redirect_uri,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

type GetOIDCProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type UpdateOIDCProviderRequest struct {
	Name    *string                   `json:"name,omitempty"`
	Enabled *bool                     `json:"enabled,omitempty"`
	OIDC    *UpdateOIDCProviderConfig `json:"oidc,omitempty"`
}

type UpdateOIDCProviderConfig struct {
	IssuerURL    *string `json:"issuer_url,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
	RedirectURI  *string `json:"redirect_uri,omitempty"`
}

type UpdateOIDCProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type DeleteOIDCProviderResponse struct {
	Message string `json:"message"`
}

func (s *E2ETestSuite) TestProvider() {
	s.Run("Create OIDC provider", func() {
		req := CreateOIDCProviderRequest{
			Name:    "test-oidc-" + uuid.New().String(),
			Type:    "OIDC",
			Enabled: true,
			OIDC: &CreateOIDCProviderConfig{
				IssuerURL:    "https://accounts.google.com",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				RedirectURI:  "https://example.com/callback",
				Scopes:       []string{"openid", "profile", "email"},
			},
		}

		resp, err := s.mgmtClient.Post(ProvidersPath, req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusCreated, resp.StatusCode)

		var providerResp CreateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&providerResp)
		s.Require().NoError(err)

		s.Assert().NotEmpty(providerResp.ID)
		s.Assert().Equal(req.Name, providerResp.Name)
		s.Assert().Equal("OIDC", providerResp.Type)
		s.Assert().True(providerResp.Enabled)
		s.Assert().NotNil(providerResp.OIDC)
		s.Assert().Equal("https://accounts.google.com", providerResp.OIDC.IssuerURL)
		s.Assert().Equal("test-client-id", providerResp.OIDC.ClientID)
		s.Assert().Equal("https://example.com/callback", providerResp.OIDC.RedirectURI)
		s.Assert().Equal([]string{"openid", "profile", "email"}, providerResp.OIDC.Scopes)
		s.Assert().NotEmpty(providerResp.CreatedAt)
		s.Assert().NotEmpty(providerResp.UpdatedAt)
	})

	s.Run("Get provider", func() {
		providerResp := s.createTestProvider()

		resp, err := s.mgmtClient.Get(ProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var getProviderResp GetOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&getProviderResp)
		s.Require().NoError(err)

		s.Assert().Equal(providerResp.ID, getProviderResp.ID)
		s.Assert().Equal(providerResp.Name, getProviderResp.Name)
		s.Assert().NotNil(getProviderResp.OIDC)
		s.Assert().Equal("https://accounts.google.com", getProviderResp.OIDC.IssuerURL)
		s.Assert().Equal("test-client-id", getProviderResp.OIDC.ClientID)
		s.Assert().Equal("https://example.com/callback", getProviderResp.OIDC.RedirectURI)
		s.Assert().Equal([]string{"openid", "profile", "email"}, getProviderResp.OIDC.Scopes)
	})

	s.Run("Update OIDC provider", func() {
		providerResp := s.createTestProvider()

		newIssuer := "https://updated.example.com"
		newRedirectURI := "https://updated.example.com/callback"

		req := UpdateOIDCProviderRequest{
			OIDC: &UpdateOIDCProviderConfig{
				IssuerURL:   &newIssuer,
				RedirectURI: &newRedirectURI,
			},
		}

		resp, err := s.mgmtClient.Put(ProviderPath(providerResp.ID), req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp UpdateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)

		s.Assert().Equal(providerResp.ID, updateResp.ID)
		s.Assert().NotNil(updateResp.OIDC)
		s.Assert().Equal(newIssuer, updateResp.OIDC.IssuerURL)
		s.Assert().Equal(newRedirectURI, updateResp.OIDC.RedirectURI)

		// Verify the update persisted
		getResp, err := s.mgmtClient.Get(ProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, getResp.StatusCode)

		var getProviderResp GetOIDCProviderResponse
		err = json.NewDecoder(getResp.Body).Decode(&getProviderResp)
		s.Require().NoError(err)

		s.Assert().Equal(newIssuer, getProviderResp.OIDC.IssuerURL)
		s.Assert().Equal(newRedirectURI, getProviderResp.OIDC.RedirectURI)
	})

	s.Run("Update provider with new client secret", func() {
		providerResp := s.createTestProvider()

		newSecret := "new-client-secret"
		req := UpdateOIDCProviderRequest{
			OIDC: &UpdateOIDCProviderConfig{
				ClientSecret: &newSecret,
			},
		}

		resp, err := s.mgmtClient.Put(ProviderPath(providerResp.ID), req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp UpdateOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)

		s.Assert().Equal(providerResp.ID, updateResp.ID)
	})

	s.Run("Delete provider", func() {
		providerResp := s.createTestProvider()

		// Delete the provider
		resp, err := s.mgmtClient.Delete(ProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var deleteResp DeleteOIDCProviderResponse
		err = json.NewDecoder(resp.Body).Decode(&deleteResp)
		s.Require().NoError(err)
		s.Assert().Equal("provider deleted", deleteResp.Message)

		// Verify the provider is deleted
		getResp, err := s.mgmtClient.Get(ProviderPath(providerResp.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
	})
}

func (s *E2ETestSuite) createTestProvider() *CreateOIDCProviderResponse {
	req := CreateOIDCProviderRequest{
		Name:    "test-oidc-" + uuid.New().String(),
		Type:    "OIDC",
		Enabled: true,
		OIDC: &CreateOIDCProviderConfig{
			IssuerURL:    "https://accounts.google.com",
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURI:  "https://example.com/callback",
			Scopes:       []string{"openid", "profile", "email"},
		},
	}

	resp, err := s.mgmtClient.Post(ProvidersPath, req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	var providerResp CreateOIDCProviderResponse
	err = json.NewDecoder(resp.Body).Decode(&providerResp)
	s.Require().NoError(err)

	return &providerResp
}
