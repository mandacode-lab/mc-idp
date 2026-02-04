package e2e

import (
	"encoding/json"
	"net/http"
)

type CreateSigningKeyRequest struct {
	Algorithm string `json:"algorithm"`
}

type CreateSigningKeyResponse struct {
	KID       string `json:"kid"`
	Algorithm string `json:"algorithm"`
}

type GetSigningKeyResponse struct {
	KID       string `json:"kid"`
	Algorithm string `json:"algorithm"`
}

func (s *E2ETestSuite) TestSigningKey() {
	s.Run("Create signing key", func() {
		// Create signing key
		req := CreateSigningKeyRequest{
			Algorithm: "RS256",
		}

		resp, err := s.mgmtClient.Post(SigningKeysPath, req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, resp.StatusCode)

		var createResp CreateSigningKeyResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		s.Require().NoError(err)

		// Verify response
		s.Assert().NotEmpty(createResp.KID)
		s.Assert().Equal("RS256", createResp.Algorithm)

		// Get the created signing key
		s.Run("Get signing key", func() {
			getResp, err := s.mgmtClient.Get(SigningKeyPath(createResp.KID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, getResp.StatusCode)

			var keyResp GetSigningKeyResponse
			err = json.NewDecoder(getResp.Body).Decode(&keyResp)
			s.Require().NoError(err)

			s.Assert().Equal(createResp.KID, keyResp.KID)
			s.Assert().Equal("RS256", keyResp.Algorithm)
		})

		// Delete the signing key
		s.Run("Delete signing key", func() {
			delResp, err := s.mgmtClient.Delete(SigningKeyPath(createResp.KID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusOK, delResp.StatusCode)

			// Verify deletion - should return 404
			getResp, err := s.mgmtClient.Get(SigningKeyPath(createResp.KID)).Do()
			s.Require().NoError(err)
			s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
		})
	})

	s.Run("Create signing key with RS384 algorithm", func() {
		req := CreateSigningKeyRequest{
			Algorithm: "RS384",
		}

		resp, err := s.mgmtClient.Post(SigningKeysPath, req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusCreated, resp.StatusCode)

		var createResp CreateSigningKeyResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		s.Require().NoError(err)

		s.Assert().NotEmpty(createResp.KID)
		s.Assert().Equal("RS384", createResp.Algorithm)
	})

	s.Run("Create signing key with invalid algorithm", func() {
		req := CreateSigningKeyRequest{
			Algorithm: "INVALID",
		}

		resp, err := s.mgmtClient.Post(SigningKeysPath, req).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusBadRequest, resp.StatusCode)
	})

	s.Run("Get non-existent signing key", func() {
		kid := "non-existent-key-id"

		resp, err := s.mgmtClient.Get(SigningKeyPath(kid)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})

	s.Run("Delete non-existent signing key", func() {
		kid := "non-existent-key-id"

		resp, err := s.mgmtClient.Delete(SigningKeyPath(kid)).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, resp.StatusCode)
	})
}
