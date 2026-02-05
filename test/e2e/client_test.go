package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type CreatePoolRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Issuer      string `json:"issuer"`
}

type CreatePoolResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Issuer      string `json:"issuer"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateClientRequest struct {
	PoolID    string   `json:"pool_id"`
	Name      string   `json:"name"`
	Audiences []string `json:"audiences"`
}

type CreateClientResponse struct {
	PoolID       string   `json:"pool_id"`
	Name         string   `json:"name"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	Audiences    []string `json:"audiences"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

type GetClientResponse struct {
	PoolID    string   `json:"pool_id"`
	Name      string   `json:"name"`
	ClientID  string   `json:"client_id"`
	Audiences []string `json:"audiences"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

type ListClientsResponse struct {
	Clients []ClientView `json:"clients"`
	Total   int          `json:"total"`
}

type ClientView struct {
	PoolID    string   `json:"pool_id"`
	Name      string   `json:"name"`
	ClientID  string   `json:"client_id"`
	Audiences []string `json:"audiences"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

type UpdateClientRequest struct {
	Name      *string   `json:"name,omitempty"`
	Audiences *[]string `json:"audiences,omitempty"`
}

type UpdateClientResponse struct {
	Message string `json:"message"`
}

type DeleteClientResponse struct {
	Message string `json:"message"`
}

func (s *E2ETestSuite) TestCreatePool() {
	req := CreatePoolRequest{
		Name:        "test-pool",
		Description: "Test pool for e2e tests",
		Issuer:      "https://test.example.com",
	}

	resp, err := s.mgmtClient.Post(PoolsPath, req).Do()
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
}

func (s *E2ETestSuite) TestCreateClient() {
	poolResp := s.createTestPool()

	req := CreateClientRequest{
		PoolID:    poolResp.ID,
		Name:      "test-client",
		Audiences: []string{"https://example.com"},
	}

	resp, err := s.mgmtClient.Post(ClientsPath, req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	var clientResp CreateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&clientResp)
	s.Require().NoError(err)

	s.Assert().NotEmpty(clientResp.ClientID)
	s.Assert().NotEmpty(clientResp.ClientSecret)
	s.Assert().Equal(poolResp.ID, clientResp.PoolID)
	s.Assert().Equal(req.Name, clientResp.Name)
	s.Assert().Equal(req.Audiences, clientResp.Audiences)
	s.Assert().NotEmpty(clientResp.CreatedAt)
	s.Assert().NotEmpty(clientResp.UpdatedAt)
}

func (s *E2ETestSuite) TestGetClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	resp, err := s.mgmtClient.Get(ClientPath(clientResp.ClientID)).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	var getClientResp GetClientResponse
	err = json.NewDecoder(resp.Body).Decode(&getClientResp)
	s.Require().NoError(err)

	s.Assert().Equal(clientResp.ClientID, getClientResp.ClientID)
	s.Assert().Equal(clientResp.PoolID, getClientResp.PoolID)
	s.Assert().Equal(clientResp.Name, getClientResp.Name)
	s.Assert().Equal(clientResp.Audiences, getClientResp.Audiences)
	s.Assert().NotEmpty(getClientResp.CreatedAt)
	s.Assert().NotEmpty(getClientResp.UpdatedAt)
}

func (s *E2ETestSuite) TestListClients() {
	poolResp := s.createTestPool()
	_ = s.createTestClient(poolResp.ID)
	_ = s.createTestClient(poolResp.ID)

	queryParams := map[string]string{
		"pool_id": poolResp.ID,
		"limit":   "10",
		"offset":  "0",
	}

	resp, err := s.mgmtClient.Get(ClientsPath).WithQueries(queryParams).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	var listResp ListClientsResponse
	err = json.NewDecoder(resp.Body).Decode(&listResp)
	s.Require().NoError(err)

	s.Assert().GreaterOrEqual(len(listResp.Clients), 2)
	s.Assert().GreaterOrEqual(listResp.Total, 2)
}

func (s *E2ETestSuite) TestUpdateClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	newName := "updated-client"
	req := UpdateClientRequest{
		Name: &newName,
	}

	resp, err := s.mgmtClient.Put(ClientPath(clientResp.ClientID), req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	var updateResp UpdateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&updateResp)
	s.Require().NoError(err)
	s.Assert().Equal("client updated", updateResp.Message)

	getResp, err := s.mgmtClient.Get(ClientPath(clientResp.ClientID)).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, getResp.StatusCode)

	var updatedClient GetClientResponse
	err = json.NewDecoder(getResp.Body).Decode(&updatedClient)
	s.Require().NoError(err)

	s.Assert().Equal(clientResp.ClientID, updatedClient.ClientID)
	s.Assert().Equal(newName, updatedClient.Name)
	s.Assert().Equal(clientResp.Audiences, updatedClient.Audiences)
}

func (s *E2ETestSuite) TestDeleteClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	resp, err := s.mgmtClient.Delete(ClientPath(clientResp.ClientID)).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	var deleteResp DeleteClientResponse
	err = json.NewDecoder(resp.Body).Decode(&deleteResp)
	s.Require().NoError(err)
	s.Assert().Equal("client deleted", deleteResp.Message)

	getResp, err := s.mgmtClient.Get(ClientPath(clientResp.ClientID)).Do()
	s.Require().NoError(err)
	s.Assert().Equal(http.StatusNotFound, getResp.StatusCode)
}

func (s *E2ETestSuite) createTestPool() *CreatePoolResponse {
	req := CreatePoolRequest{
		Name:        "test-pool-" + uuid.New().String(),
		Description: "Test pool for e2e tests",
		Issuer:      "https://test.example.com",
	}

	resp, err := s.mgmtClient.Post(PoolsPath, req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	var poolResp CreatePoolResponse
	err = json.NewDecoder(resp.Body).Decode(&poolResp)
	s.Require().NoError(err)

	return &poolResp
}

func (s *E2ETestSuite) createTestClient(poolID string) *CreateClientResponse {
	req := CreateClientRequest{
		PoolID:    poolID,
		Name:      "test-client-" + uuid.New().String(),
		Audiences: []string{"https://example.com"},
	}

	resp, err := s.mgmtClient.Post(ClientsPath, req).Do()
	s.Require().NoError(err)
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	var clientResp CreateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&clientResp)
	s.Require().NoError(err)

	return &clientResp
}
