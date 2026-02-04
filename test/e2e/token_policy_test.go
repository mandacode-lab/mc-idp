package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CreateTokenPolicyRequest struct {
	PoolID    string   `json:"pool_id"`
	Name      string   `json:"name"`
	TokenType string   `json:"token_type"`
	Audiences []string `json:"audiences"`
	Duration  int64    `json:"duration"` // Duration in seconds
	KeyID     string   `json:"key_id"`
}

type CreateTokenPolicyResponse struct {
	PolicyID string `json:"policy_id"`
}

type GetTokenPolicyResponse struct {
	PolicyID     string   `json:"policy_id"`
	PoolID       string   `json:"pool_id"`
	Name         string   `json:"name"`
	TokenType    string   `json:"token_type"`
	Audiences    []string `json:"audiences"`
	Duration     int64    `json:"duration"`
	CurrentKeyID string   `json:"current_key_id"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

type UpdateTokenPolicyRequest struct {
	Name      *string   `json:"name"`
	Audiences *[]string `json:"audiences"`
	Duration  *int64    `json:"duration"`
	KeyID     *string   `json:"key_id"`
}

type UpdateTokenPolicyResponse struct {
	Message string `json:"message"`
}

type ListTokenPoliciesResponse struct {
	Policies []TokenPolicyView `json:"policies"`
}

type TokenPolicyView struct {
	PolicyID  string `json:"policy_id"`
	PoolID    string `json:"pool_id"`
	Name      string `json:"name"`
	TokenType string `json:"token_type"`
}

func (s *E2ETestSuite) TestTokenPolicy() {
	s.Run("Create token policy", func() {
		// First create a pool
		poolReq := CreatePoolRequest{
			Name:        "test-token-policy-pool",
			Description: "Test pool for token policy",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, poolResp.StatusCode)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		// Create a signing key
		keyReq := CreateSigningKeyRequest{
			Algorithm: "RS256",
		}

		keyResp, err := s.mgmtClient.Post(SigningKeysPath, keyReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, keyResp.StatusCode)

		var key CreateSigningKeyResponse
		err = json.NewDecoder(keyResp.Body).Decode(&key)
		s.Require().NoError(err)

		// Create token policy
		policyReq := CreateTokenPolicyRequest{
			PoolID:    pool.ID,
			Name:      "test-policy-" + uuid.New().String(),
			TokenType: "ACCESS",
			Audiences: []string{"https://test.example.com"},
			Duration:  3600, // 1 hour
			KeyID:     key.KID,
		}

		policyResp, err := s.mgmtClient.Post(TokenPoliciesPath, policyReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, policyResp.StatusCode)

		var policy CreateTokenPolicyResponse
		err = json.NewDecoder(policyResp.Body).Decode(&policy)
		s.Require().NoError(err)

		s.Assert().NotEmpty(policy.PolicyID)

		// Get the created token policy
		s.Run("Get token policy", func() {
			getResp, err := s.mgmtClient.Get(TokenPolicyPath(policy.PolicyID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, getResp.StatusCode)

			var tp GetTokenPolicyResponse
			err = json.NewDecoder(getResp.Body).Decode(&tp)
			s.Require().NoError(err)

			s.Assert().Equal(policy.PolicyID, tp.PolicyID)
			s.Assert().Equal("ACCESS", tp.TokenType)
			s.Assert().Equal(int64(3600), tp.Duration)
			s.Assert().Equal(key.KID, tp.CurrentKeyID)
		})

		// Update the token policy
		s.Run("Update token policy", func() {
			newName := "updated-policy-" + uuid.New().String()
			newDuration := int64(7200) // 2 hours

			updateReq := UpdateTokenPolicyRequest{
				Name:     &newName,
				Duration: &newDuration,
			}

			updateResp, err := s.mgmtClient.Put(TokenPolicyPath(policy.PolicyID), updateReq).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, updateResp.StatusCode)

			var ur UpdateTokenPolicyResponse
			err = json.NewDecoder(updateResp.Body).Decode(&ur)
			s.Require().NoError(err)

			s.Assert().Equal("token policy updated", ur.Message)

			// Verify update
			getResp, err := s.mgmtClient.Get(TokenPolicyPath(policy.PolicyID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, getResp.StatusCode)

			var tp GetTokenPolicyResponse
			err = json.NewDecoder(getResp.Body).Decode(&tp)
			s.Require().NoError(err)

			s.Assert().Equal(newName, tp.Name)
			s.Assert().Equal(newDuration, tp.Duration)
		})

		// Update token policy with new signing key
		s.Run("Update token policy with new signing key", func() {
			// Create a new signing key
			newKeyReq := CreateSigningKeyRequest{
				Algorithm: "RS384",
			}

			newKeyResp, err := s.mgmtClient.Post(SigningKeysPath, newKeyReq).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusCreated, newKeyResp.StatusCode)

			var newKey CreateSigningKeyResponse
			err = json.NewDecoder(newKeyResp.Body).Decode(&newKey)
			s.Require().NoError(err)

			// Update policy with new key
			updateReq := UpdateTokenPolicyRequest{
				KeyID: &newKey.KID,
			}

			updateResp, err := s.mgmtClient.Put(TokenPolicyPath(policy.PolicyID), updateReq).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, updateResp.StatusCode)

			// Verify update
			getResp, err := s.mgmtClient.Get(TokenPolicyPath(policy.PolicyID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, getResp.StatusCode)

			var tp GetTokenPolicyResponse
			err = json.NewDecoder(getResp.Body).Decode(&tp)
			s.Require().NoError(err)

			s.Assert().Equal(newKey.KID, tp.CurrentKeyID)
		})

		// List token policies
		s.Run("List token policies", func() {
			listResp, err := s.mgmtClient.Get(TokenPoliciesPath).
				WithQuery("pool_id", pool.ID).
				WithQuery("limit", "10").
				Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, listResp.StatusCode)

			var list ListTokenPoliciesResponse
			err = json.NewDecoder(listResp.Body).Decode(&list)
			s.Require().NoError(err)

			s.Assert().GreaterOrEqual(len(list.Policies), 1)
		})

		// Delete the token policy
		s.Run("Delete token policy", func() {
			delResp, err := s.mgmtClient.Delete(TokenPolicyPath(policy.PolicyID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, delResp.StatusCode)

			// Verify deletion
			getResp, err := s.mgmtClient.Get(TokenPolicyPath(policy.PolicyID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
		})
	})

	s.Run("Get non-existent token policy", func() {
		policyID := uuid.New().String()

		resp, err := s.mgmtClient.Get(TokenPolicyPath(policyID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})

	s.Run("Delete non-existent token policy", func() {
		policyID := uuid.New().String()

		resp, err := s.mgmtClient.Delete(TokenPolicyPath(policyID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})

	s.Run("Create token policy with invalid pool_id", func() {
		req := CreateTokenPolicyRequest{
			PoolID:    uuid.New().String(),
			Name:      "test-policy",
			TokenType: "ACCESS",
			Audiences: []string{"https://test.example.com"},
			Duration:  3600,
			KeyID:     "some-key-id",
		}

		resp, err := s.mgmtClient.Post(TokenPoliciesPath, req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})

	s.Run("Create token policy with invalid token_type", func() {
		poolReq := CreatePoolRequest{
			Name:        "test-pool-invalid-type",
			Description: "Test pool",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		keyReq := CreateSigningKeyRequest{
			Algorithm: "RS256",
		}

		keyResp, err := s.mgmtClient.Post(SigningKeysPath, keyReq).Do()
		s.Require().NoError(err)

		var key CreateSigningKeyResponse
		err = json.NewDecoder(keyResp.Body).Decode(&key)
		s.Require().NoError(err)

		req := CreateTokenPolicyRequest{
			PoolID:    pool.ID,
			Name:      "test-policy",
			TokenType: "INVALID",
			Audiences: []string{"https://test.example.com"},
			Duration:  3600,
			KeyID:     key.KID,
		}

		resp, err := s.mgmtClient.Post(TokenPoliciesPath, req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusBadRequest, resp.StatusCode)
	})
}
