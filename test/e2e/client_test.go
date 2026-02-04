package e2e

import (
	"encoding/json"
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	resp, err := s.mgmtClient.Post("/v1/pools", req).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusCreated, resp.StatusCode)

	var poolResp CreatePoolResponse
	err = json.NewDecoder(resp.Body).Decode(&poolResp)
	require.NoError(s.T(), err)

	assert.NotEmpty(s.T(), poolResp.ID)
	assert.Equal(s.T(), req.Name, poolResp.Name)
	assert.Equal(s.T(), req.Description, poolResp.Description)
	assert.Equal(s.T(), req.Issuer, poolResp.Issuer)
	assert.NotEmpty(s.T(), poolResp.CreatedAt)
	assert.NotEmpty(s.T(), poolResp.UpdatedAt)
}

func (s *E2ETestSuite) TestCreateClient() {
	poolResp := s.createTestPool()

	req := CreateClientRequest{
		PoolID:    poolResp.ID,
		Name:      "test-client",
		Audiences: []string{"https://example.com"},
	}

	resp, err := s.mgmtClient.Post("/v1/clients", req).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusCreated, resp.StatusCode)

	var clientResp CreateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&clientResp)
	require.NoError(s.T(), err)

	assert.NotEmpty(s.T(), clientResp.ClientID)
	assert.NotEmpty(s.T(), clientResp.ClientSecret)
	assert.Equal(s.T(), poolResp.ID, clientResp.PoolID)
	assert.Equal(s.T(), req.Name, clientResp.Name)
	assert.Equal(s.T(), req.Audiences, clientResp.Audiences)
	assert.NotEmpty(s.T(), clientResp.CreatedAt)
	assert.NotEmpty(s.T(), clientResp.UpdatedAt)
}

func (s *E2ETestSuite) TestGetClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	resp, err := s.mgmtClient.Get("/v1/clients/" + clientResp.ClientID).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, resp.StatusCode)

	var getClientResp GetClientResponse
	err = json.NewDecoder(resp.Body).Decode(&getClientResp)
	require.NoError(s.T(), err)

	assert.Equal(s.T(), clientResp.ClientID, getClientResp.ClientID)
	assert.Equal(s.T(), clientResp.PoolID, getClientResp.PoolID)
	assert.Equal(s.T(), clientResp.Name, getClientResp.Name)
	assert.Equal(s.T(), clientResp.Audiences, getClientResp.Audiences)
	assert.NotEmpty(s.T(), getClientResp.CreatedAt)
	assert.NotEmpty(s.T(), getClientResp.UpdatedAt)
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

	resp, err := s.mgmtClient.Get("/v1/clients").WithQueries(queryParams).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, resp.StatusCode)

	var listResp ListClientsResponse
	err = json.NewDecoder(resp.Body).Decode(&listResp)
	require.NoError(s.T(), err)

	assert.GreaterOrEqual(s.T(), len(listResp.Clients), 2)
	assert.GreaterOrEqual(s.T(), listResp.Total, 2)
}

func (s *E2ETestSuite) TestUpdateClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	newName := "updated-client"
	req := UpdateClientRequest{
		Name: &newName,
	}

	resp, err := s.mgmtClient.Put("/v1/clients/"+clientResp.ClientID, req).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, resp.StatusCode)

	var updateResp UpdateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&updateResp)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "client updated", updateResp.Message)

	getResp, err := s.mgmtClient.Get("/v1/clients/" + clientResp.ClientID).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, getResp.StatusCode)

	var updatedClient GetClientResponse
	err = json.NewDecoder(getResp.Body).Decode(&updatedClient)
	require.NoError(s.T(), err)

	assert.Equal(s.T(), clientResp.ClientID, updatedClient.ClientID)
	assert.Equal(s.T(), newName, updatedClient.Name)
	assert.Equal(s.T(), clientResp.Audiences, updatedClient.Audiences)
}

func (s *E2ETestSuite) TestDeleteClient() {
	poolResp := s.createTestPool()
	clientResp := s.createTestClient(poolResp.ID)

	resp, err := s.mgmtClient.Delete("/v1/clients/" + clientResp.ClientID).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusOK, resp.StatusCode)

	var deleteResp DeleteClientResponse
	err = json.NewDecoder(resp.Body).Decode(&deleteResp)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "client deleted", deleteResp.Message)

	getResp, err := s.mgmtClient.Get("/v1/clients/" + clientResp.ClientID).Do()
	require.NoError(s.T(), err)
	assert.Equal(s.T(), http.StatusNotFound, getResp.StatusCode)
}

func (s *E2ETestSuite) createTestPool() *CreatePoolResponse {
	req := CreatePoolRequest{
		Name:        "test-pool-" + s.T().Name(),
		Description: "Test pool for e2e tests",
		Issuer:      "https://test.example.com",
	}

	resp, err := s.mgmtClient.Post("/v1/pools", req).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusCreated, resp.StatusCode)

	var poolResp CreatePoolResponse
	err = json.NewDecoder(resp.Body).Decode(&poolResp)
	require.NoError(s.T(), err)

	return &poolResp
}

func (s *E2ETestSuite) createTestClient(poolID string) *CreateClientResponse {
	req := CreateClientRequest{
		PoolID:    poolID,
		Name:      "test-client-" + s.T().Name(),
		Audiences: []string{"https://example.com"},
	}

	resp, err := s.mgmtClient.Post("/v1/clients", req).Do()
	require.NoError(s.T(), err)
	require.Equal(s.T(), http.StatusCreated, resp.StatusCode)

	var clientResp CreateClientResponse
	err = json.NewDecoder(resp.Body).Decode(&clientResp)
	require.NoError(s.T(), err)

	return &clientResp
}
