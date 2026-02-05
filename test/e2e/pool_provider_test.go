package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type AddProviderToPoolRequest struct {
	PoolID     string `json:"pool_id"`
	ProviderID string `json:"provider_id"`
}

type AddProviderToPoolResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type UpdatePoolProviderRequest struct {
	Enabled *bool `json:"enabled"`
}

type UpdatePoolProviderResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type ClaimDefinitionView struct {
	ClaimKey    string `json:"claim_key"`
	ClaimTarget string `json:"claim_target"`
	ClaimFormat string `json:"claim_format"`
	Required    bool   `json:"required"`
}

func (s *E2ETestSuite) TestPoolProvider() {
	s.Run("Add provider to pool", func() {
		// First create a pool
		poolReq := CreatePoolRequest{
			Name:        "test-pool-provider-pool",
			Description: "Test pool for pool provider",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, poolResp.StatusCode)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		// Create an OIDC provider (which also creates a Provider)
		oidcProviderReq := CreateOIDCProviderRequest{
			Name:    "test-oidc-provider-" + uuid.New().String(),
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

		oidcProviderResp, err := s.mgmtClient.Post(ProvidersPath, oidcProviderReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, oidcProviderResp.StatusCode)

		var oidcProvider CreateOIDCProviderResponse
		err = json.NewDecoder(oidcProviderResp.Body).Decode(&oidcProvider)
		s.Require().NoError(err)

		// Verify the provider exists
		getProviderResp, err := s.mgmtClient.Get(ProviderPath(oidcProvider.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusOK, getProviderResp.StatusCode, "Provider should exist after OIDC provider creation")

		// Add provider to pool
		addReq := AddProviderToPoolRequest{
			PoolID:     pool.ID,
			ProviderID: oidcProvider.ID,
		}

		// Note: AddProviderToPoolRequest doesn't have Enabled field in test,
		// but the handler has default enabled=false if not specified

		addResp, err := s.mgmtClient.Post(PoolProvidersPath(pool.ID), addReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, addResp.StatusCode)

		var addRespData AddProviderToPoolResponse
		err = json.NewDecoder(addResp.Body).Decode(&addRespData)
		s.Require().NoError(err)

		s.Assert().Equal(pool.ID, addRespData.PoolID)
		s.Assert().Equal(oidcProvider.ID, addRespData.ProviderID)
		s.Assert().False(addRespData.Enabled) // Default is false

		// Update pool provider (disable)
		s.Run("Update pool provider", func() {
			enabled := false
			updateReq := UpdatePoolProviderRequest{
				Enabled: &enabled,
			}

			updateResp, err := s.mgmtClient.Put(PoolProviderPath(pool.ID, oidcProvider.ID), updateReq).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, updateResp.StatusCode)

			var updateRespData UpdatePoolProviderResponse
			err = json.NewDecoder(updateResp.Body).Decode(&updateRespData)
			s.Require().NoError(err)

			s.Assert().False(updateRespData.Enabled)
		})

		// Re-enable provider
		s.Run("Re-enable pool provider", func() {
			enabled := true
			updateReq := UpdatePoolProviderRequest{
				Enabled: &enabled,
			}

			updateResp, err := s.mgmtClient.Put(PoolProviderPath(pool.ID, oidcProvider.ID), updateReq).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, updateResp.StatusCode)

			var updateRespData UpdatePoolProviderResponse
			err = json.NewDecoder(updateResp.Body).Decode(&updateRespData)
			s.Require().NoError(err)

			s.Assert().True(updateRespData.Enabled)
		})

		// Delete provider from pool
		s.Run("Delete provider from pool", func() {
			delResp, err := s.mgmtClient.Delete(PoolProviderPath(pool.ID, oidcProvider.ID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, delResp.StatusCode)

			// Verify deletion by trying to delete again (idempotent delete returns 200)
			delResp2, err := s.mgmtClient.Delete(PoolProviderPath(pool.ID, oidcProvider.ID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, delResp2.StatusCode)
		})
	})

	s.Run("Add provider to pool with invalid pool_id", func() {
		// Create an OIDC provider
		oidcProviderReq := CreateOIDCProviderRequest{
			Name:    "test-oidc-provider-" + uuid.New().String(),
			Type:    "OIDC",
			Enabled: true,
			OIDC: &CreateOIDCProviderConfig{
				IssuerURL:    "https://accounts.google.com",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				RedirectURI:  "https://example.com/callback",
				Scopes:       []string{"openid", "profile"},
			},
		}

		oidcProviderResp, err := s.mgmtClient.Post(ProvidersPath, oidcProviderReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, oidcProviderResp.StatusCode)

		var oidcProvider CreateOIDCProviderResponse
		err = json.NewDecoder(oidcProviderResp.Body).Decode(&oidcProvider)
		s.Require().NoError(err)

		// Try to add to non-existent pool
		invalidPoolID := uuid.New().String()
		addReq := AddProviderToPoolRequest{
			PoolID:     invalidPoolID,
			ProviderID: oidcProvider.ID,
		}

		addResp, err := s.mgmtClient.Post(PoolProviderPath(invalidPoolID, oidcProvider.ID), addReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, addResp.StatusCode)
	})

	s.Run("Add provider to pool with invalid provider_id", func() {
		// Create a pool
		poolReq := CreatePoolRequest{
			Name:        "test-pool-invalid-provider",
			Description: "Test pool",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, poolResp.StatusCode)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		// Try to add non-existent provider
		invalidProviderID := uuid.New().String()
		addReq := AddProviderToPoolRequest{
			PoolID:     pool.ID,
			ProviderID: invalidProviderID,
		}

		addResp, err := s.mgmtClient.Post(PoolProviderPath(pool.ID, invalidProviderID), addReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, addResp.StatusCode)
	})

	s.Run("Get non-existent pool provider", func() {
		poolID := uuid.New().String()
		providerID := uuid.New().String()

		resp, err := s.mgmtClient.Get(PoolProviderPath(poolID, providerID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})

	s.Run("Update non-existent pool provider", func() {
		poolID := uuid.New().String()
		providerID := uuid.New().String()
		enabled := false

		updateReq := UpdatePoolProviderRequest{
			Enabled: &enabled,
		}

		resp, err := s.mgmtClient.Put(PoolProviderPath(poolID, providerID), updateReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})
}
