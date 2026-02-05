package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type JWKResponse struct {
	Kty string `json:"kty"` // Key type (e.g., "RSA")
	Use string `json:"use"` // Key use (e.g., "sig")
	Kid string `json:"kid"` // Key ID
	N   string `json:"n"`   // Modulus for RSA
	E   string `json:"e"`   // Exponent for RSA
	Alg string `json:"alg"` // Algorithm (e.g., "RS256")
}

type JWKSetResponse struct {
	Keys []JWKResponse `json:"keys"`
}

func (s *E2ETestSuite) TestJWKS() {
	s.Run("Get JWKS for pool with token policy", func() {
		// Create a pool
		poolReq := CreatePoolRequest{
			Name:        "test-jwks-pool",
			Description: "Test pool for JWKS",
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

		// Create token policy with signing key
		policyReq := CreateTokenPolicyRequest{
			PoolID:    pool.ID,
			Name:      "test-policy-" + uuid.New().String(),
			TokenType: "ACCESS",
			Audiences: []string{"https://test.example.com"},
			Duration:  3600,
			KeyID:     key.KID,
		}

		policyResp, err := s.mgmtClient.Post(TokenPoliciesPath, policyReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, policyResp.StatusCode)

		// Get JWKS for the pool
		jwksResp, err := s.authClient.Get(JWKSPath(pool.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusOK, jwksResp.StatusCode)

		var jwks JWKSetResponse
		err = json.NewDecoder(jwksResp.Body).Decode(&jwks)
		s.Require().NoError(err)

		// Verify JWKS contains the signing key
		s.Assert().GreaterOrEqual(len(jwks.Keys), 1)

		// Find the key we created
		var foundKey *JWKResponse
		for _, jwk := range jwks.Keys {
			if jwk.Kid == key.KID {
				foundKey = &jwk
				break
			}
		}

		s.Require().NotNil(foundKey, "Signing key should be in JWKS")
		s.Assert().Equal("RSA", foundKey.Kty)
		s.Assert().Equal("sig", foundKey.Use)
		s.Assert().Equal(key.KID, foundKey.Kid)
		s.Assert().NotEmpty(foundKey.N)
		s.Assert().NotEmpty(foundKey.E)
		s.Assert().Equal("RS256", foundKey.Alg)
	})

	s.Run("Get JWKS for pool with multiple token policies", func() {
		// Create a pool
		poolReq := CreatePoolRequest{
			Name:        "test-jwks-multiple-pool",
			Description: "Test pool for multiple JWKS",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, poolResp.StatusCode)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		// Create two signing keys
		key1Req := CreateSigningKeyRequest{
			Algorithm: "RS256",
		}

		key1Resp, err := s.mgmtClient.Post(SigningKeysPath, key1Req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, key1Resp.StatusCode)

		var key1 CreateSigningKeyResponse
		err = json.NewDecoder(key1Resp.Body).Decode(&key1)
		s.Require().NoError(err)

		key2Req := CreateSigningKeyRequest{
			Algorithm: "RS384",
		}

		key2Resp, err := s.mgmtClient.Post(SigningKeysPath, key2Req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, key2Resp.StatusCode)

		var key2 CreateSigningKeyResponse
		err = json.NewDecoder(key2Resp.Body).Decode(&key2)
		s.Require().NoError(err)

		// Create ACCESS token policy with first key
		accessPolicyReq := CreateTokenPolicyRequest{
			PoolID:    pool.ID,
			Name:      "access-policy-" + uuid.New().String(),
			TokenType: "ACCESS",
			Audiences: []string{"https://test.example.com"},
			Duration:  3600,
			KeyID:     key1.KID,
		}

		accessPolicyResp, err := s.mgmtClient.Post(TokenPoliciesPath, accessPolicyReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, accessPolicyResp.StatusCode)

		// Create REFRESH token policy with second key
		refreshPolicyReq := CreateTokenPolicyRequest{
			PoolID:    pool.ID,
			Name:      "refresh-policy-" + uuid.New().String(),
			TokenType: "REFRESH",
			Audiences: []string{"https://test.example.com"},
			Duration:  7200,
			KeyID:     key2.KID,
		}

		refreshPolicyResp, err := s.mgmtClient.Post(TokenPoliciesPath, refreshPolicyReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, refreshPolicyResp.StatusCode)

		// Get JWKS for the pool
		jwksResp, err := s.authClient.Get(JWKSPath(pool.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusOK, jwksResp.StatusCode)

		var jwks JWKSetResponse
		err = json.NewDecoder(jwksResp.Body).Decode(&jwks)
		s.Require().NoError(err)

		// Verify JWKS contains both keys
		s.Assert().GreaterOrEqual(len(jwks.Keys), 2)

		// Verify both keys are present
		keyIDs := make(map[string]bool)
		for _, jwk := range jwks.Keys {
			keyIDs[jwk.Kid] = true
		}

		s.Assert().True(keyIDs[key1.KID], "First signing key should be in JWKS")
		s.Assert().True(keyIDs[key2.KID], "Second signing key should be in JWKS")

		// Verify key types
		for _, jwk := range jwks.Keys {
			if jwk.Kid == key1.KID {
				s.Assert().Equal("RSA", jwk.Kty)
				s.Assert().Equal("RS256", jwk.Alg)
			}
			if jwk.Kid == key2.KID {
				s.Assert().Equal("RSA", jwk.Kty)
				s.Assert().Equal("RS384", jwk.Alg)
			}
		}
	})

	s.Run("Get JWKS for non-existent pool", func() {
		poolID := uuid.New().String()

		resp, err := s.authClient.Get(JWKSPath(poolID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusOK, resp.StatusCode)

		var jwksResp JWKSetResponse
		err = json.NewDecoder(resp.Body).Decode(&jwksResp)
		s.Require().NoError(err)
		s.Assert().Empty(jwksResp.Keys)
	})

	s.Run("Get JWKS for pool with no token policies", func() {
		// Create a pool without token policies
		poolReq := CreatePoolRequest{
			Name:        "test-jwks-empty-pool",
			Description: "Test pool with no token policies",
			Issuer:      "https://test.example.com",
		}

		poolResp, err := s.mgmtClient.Post(PoolsPath, poolReq).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, poolResp.StatusCode)

		var pool CreatePoolResponse
		err = json.NewDecoder(poolResp.Body).Decode(&pool)
		s.Require().NoError(err)

		// Get JWKS for the pool
		jwksResp, err := s.authClient.Get(JWKSPath(pool.ID)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusOK, jwksResp.StatusCode)

		var jwks JWKSetResponse
		err = json.NewDecoder(jwksResp.Body).Decode(&jwks)
		s.Require().NoError(err)

		// JWKS should be empty for pool with no token policies
		s.Assert().Equal(0, len(jwks.Keys))
	})
}
