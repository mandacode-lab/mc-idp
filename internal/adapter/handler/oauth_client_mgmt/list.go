package oauthclientmgmt

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type OAuthClientResponse struct {
	ID            string    `json:"id" example:"cli_1234567890abcdef"`
	ClientAppID   string    `json:"client_app_id" example:"app_1234567890abcdef"`
	Provider      string    `json:"provider" example:"google"`
	OAuthClientID string    `json:"oauth_client_id" example:"google_client_id"`
	RedirectURI   string    `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes        []string  `json:"scopes" example:"email,profile"`
	CreatedAt     time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt     time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

type ListOAuthClientsResponse struct {
	Clients []OAuthClientResponse `json:"clients"`
	Total   int                   `json:"total"`
}

func toOAuthClientResponse(clientResp *in.OAuthClientResponse) OAuthClientResponse {
	return OAuthClientResponse{
		ID:            clientResp.ID.String(),
		ClientAppID:   clientResp.OAuthClient.ClientAppID.String(),
		Provider:      clientResp.OAuthClient.Provider.String(),
		OAuthClientID: clientResp.OAuthClient.OAuthClientID.String(),
		RedirectURI:   clientResp.OAuthClient.RedirectURI,
		Scopes:        clientResp.OAuthClient.Scopes,
		CreatedAt:     clientResp.OAuthClient.CreatedAt,
		UpdatedAt:     clientResp.OAuthClient.UpdatedAt,
	}
}

func toListOAuthClientsResponse(result *in.ListOAuthClientResponse) *ListOAuthClientsResponse {
	clients := make([]OAuthClientResponse, len(result.Clients))
	for i, clientResp := range result.Clients {
		clients[i] = toOAuthClientResponse(clientResp)
	}
	return &ListOAuthClientsResponse{
		Clients: clients,
		Total:   result.Total,
	}
}

// ListOAuthClients lists all OAuth clients with optional filtering
// @Summary List OAuth clients
// @Description List all OAuth clients with optional filtering by client app, provider, etc.
// @Tags oauth-clients
// @Produce json
// @Param client_app_id query string false "Client App ID for filtering"
// @Param provider query string false "Provider for filtering (google, facebook, etc.)"
// @Param limit query int false "Limit number of results (default: 20)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Param order query string false "Order by field (created_at, updated_at) (default: created_at)"
// @Success 200 {object} ListOAuthClientsResponse "List of OAuth clients"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients [get]
func (h *Handler) ListOAuthClients(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse query parameters
	usecaseReq := &in.ListOAuthClientRequest{
		Limit:  20, // default limit
		Offset: 0,  // default offset
		Order:  "created_at",
	}

	// Parse client_app_id
	if clientAppIDStr := c.Query("client_app_id"); clientAppIDStr != "" {
		clientAppID := sharedval.NewSSAMClientID(clientAppIDStr)
		usecaseReq.ClientAppID = &clientAppID
	}

	// Parse provider
	if providerStr := c.Query("provider"); providerStr != "" {
		provider, err := sharedval.NewProvider(providerStr)
		if err != nil {
			err := merr.New(merr.ErrBadRequest, "invalid provider", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Provider = &provider
	}

	// Parse limit
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			err := merr.New(merr.ErrBadRequest, "invalid limit (must be between 1 and 100)", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Limit = limit
	}

	// Parse offset
	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			err := merr.New(merr.ErrBadRequest, "invalid offset (must be >= 0)", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Offset = offset
	}

	// Parse order
	if orderStr := c.Query("order"); orderStr != "" {
		if orderStr != "created_at" && orderStr != "updated_at" {
			err := merr.New(merr.ErrBadRequest, "invalid order field (allowed: created_at, updated_at)", nil)
			_ = c.Error(err)
			return
		}
		usecaseReq.Order = orderStr
	}

	result, err := h.oauthClientMgmt.ListOAuthClients(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toListOAuthClientsResponse(result)
	c.JSON(http.StatusOK, response)
}
