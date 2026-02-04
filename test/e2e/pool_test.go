package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type UpdatePoolRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Issuer      *string `json:"issuer,omitempty"`
}

type GetPoolResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Issuer      string `json:"issuer"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type ListPoolsResponse struct {
	Pools []PoolView `json:"pools"`
}

type PoolView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Issuer      string `json:"issuer"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type DeletePoolResponse struct {
	Message string `json:"message"`
}

func (s *E2ETestSuite) TestPool() {
	s.Run("Create pool", func() {
		req := CreatePoolRequest{
			Name:        "test-pool-" + uuid.New().String(),
			Description: "Test pool for e2e tests",
			Issuer:      "https://test.example.com",
		}

		resp, err := s.mgmtClient.Post("/v1/pools", req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusCreated, resp.StatusCode)

		var poolResp CreatePoolResponse
		err = json.NewDecoder(resp.Body).Decode(&poolResp)
		s.Require().NoError(err)

		s.Assert().NotEmpty(poolResp.ID)
		s.Assert().Equal(req.Name, poolResp.Name)
		s.Assert().Equal(req.Description, poolResp.Description)
		s.Assert().Equal(req.Issuer, poolResp.Issuer)
		s.Assert().NotEmpty(poolResp.CreatedAt)
		s.Assert().NotEmpty(poolResp.UpdatedAt)
	})

	s.Run("Get pool", func() {
		poolResp := s.createTestPool()

		resp, err := s.mgmtClient.Get("/v1/pools/"+poolResp.ID).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var getPoolResp GetPoolResponse
		err = json.NewDecoder(resp.Body).Decode(&getPoolResp)
		s.Require().NoError(err)

		s.Assert().Equal(poolResp.ID, getPoolResp.ID)
		s.Assert().Equal(poolResp.Name, getPoolResp.Name)
		s.Assert().Equal(poolResp.Description, getPoolResp.Description)
		s.Assert().Equal(poolResp.Issuer, getPoolResp.Issuer)
	})

	s.Run("List pools", func() {
		// Create multiple pools
		s.createTestPool()
		s.createTestPool()
		s.createTestPool()

		queryParams := map[string]string{
			"limit":  "10",
			"offset": "0",
		}

		resp, err := s.mgmtClient.Get("/v1/pools").WithQueries(queryParams).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var listResp ListPoolsResponse
		err = json.NewDecoder(resp.Body).Decode(&listResp)
		s.Require().NoError(err)

		s.Assert().GreaterOrEqual(len(listResp.Pools), 3)
	})

	s.Run("List pools with name filter", func() {
		poolName := "filtered-pool-" + uuid.New().String()
		req := CreatePoolRequest{
			Name:        poolName,
			Description: "Test pool for filtering",
			Issuer:      "https://test.example.com",
		}

		resp, err := s.mgmtClient.Post("/v1/pools", req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusCreated, resp.StatusCode)

		var poolResp CreatePoolResponse
		err = json.NewDecoder(resp.Body).Decode(&poolResp)
		s.Require().NoError(err)

		// Filter by name
		queryParams := map[string]string{
			"name_contains": poolName[:len(poolName)-4], // Use part of the name
			"limit":         "10",
			"offset":        "0",
		}

		resp, err = s.mgmtClient.Get("/v1/pools").WithQueries(queryParams).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var listResp ListPoolsResponse
		err = json.NewDecoder(resp.Body).Decode(&listResp)
		s.Require().NoError(err)

		s.Assert().Greater(len(listResp.Pools), 0)
		// Verify our pool is in the results
		found := false
		for _, p := range listResp.Pools {
			if p.ID == poolResp.ID {
				found = true
				break
			}
		}
		s.Assert().True(found)
	})

	s.Run("Update pool", func() {
		poolResp := s.createTestPool()

		newName := "updated-pool"
		newDescription := "Updated description"
		newIssuer := "https://updated.example.com"

		req := UpdatePoolRequest{
			Name:        &newName,
			Description: &newDescription,
			Issuer:      &newIssuer,
		}

		resp, err := s.mgmtClient.Put("/v1/pools/"+poolResp.ID, req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp GetPoolResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)

		s.Assert().Equal(poolResp.ID, updateResp.ID)
		s.Assert().Equal(newName, updateResp.Name)
		s.Assert().Equal(newDescription, updateResp.Description)
		s.Assert().Equal(newIssuer, updateResp.Issuer)

		// Verify the update persisted
		getResp, err := s.mgmtClient.Get("/v1/pools/" + poolResp.ID).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, getResp.StatusCode)

		var getPoolResp GetPoolResponse
		err = json.NewDecoder(getResp.Body).Decode(&getPoolResp)
		s.Require().NoError(err)

		s.Assert().Equal(newName, getPoolResp.Name)
		s.Assert().Equal(newDescription, getPoolResp.Description)
		s.Assert().Equal(newIssuer, getPoolResp.Issuer)
	})

	s.Run("Update pool partially", func() {
		poolResp := s.createTestPool()

		// Update only name
		newName := "partially-updated-pool"
		req := UpdatePoolRequest{
			Name: &newName,
		}

		resp, err := s.mgmtClient.Put("/v1/pools/"+poolResp.ID, req).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var updateResp GetPoolResponse
		err = json.NewDecoder(resp.Body).Decode(&updateResp)
		s.Require().NoError(err)

		s.Assert().Equal(newName, updateResp.Name)
		s.Assert().Equal(poolResp.Description, updateResp.Description) // Unchanged
		s.Assert().Equal(poolResp.Issuer, updateResp.Issuer)           // Unchanged
	})

	s.Run("Delete pool", func() {
		poolResp := s.createTestPool()

		// Delete the pool
		resp, err := s.mgmtClient.Delete("/v1/pools/" + poolResp.ID).Do()
		s.Require().NoError(err)
		s.Require().Equal(http.StatusOK, resp.StatusCode)

		var deleteResp DeletePoolResponse
		err = json.NewDecoder(resp.Body).Decode(&deleteResp)
		s.Require().NoError(err)
		s.Assert().Equal("pool deleted", deleteResp.Message)

		// Verify the pool is deleted
		getResp, err := s.mgmtClient.Get("/v1/pools/"+poolResp.ID).Do()
		s.Require().NoError(err)
		s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
	})
}
