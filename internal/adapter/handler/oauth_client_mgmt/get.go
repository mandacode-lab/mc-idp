package oauthclientmgmt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type GetOAuthClientResponse struct {
	ID            string    `json:"id" example:"cli_1234567890abcdef"`
	ClientAppID   string    `json:"client_app_id" example:"app_1234567890abcdef"`
	Provider      string    `json:"provider" example:"google"`
	OAuthClientID string    `json:"oauth_client_id" example:"google_client_id"`
	RedirectURI   string    `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes        []string  `json:"scopes" example:"email,profile"`
	CreatedAt     time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt     time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toGetOAuthClientResponse(result *in.OAuthClientResponse) *GetOAuthClientResponse {
	return &GetOAuthClientResponse{
		ID:            result.ID.String(),
		ClientAppID:   result.OAuthClient.ClientAppID.String(),
		Provider:      result.OAuthClient.Provider.String(),
		OAuthClientID: result.OAuthClient.OAuthClientID.String(),
		RedirectURI:   result.OAuthClient.RedirectURI,
		Scopes:        result.OAuthClient.Scopes,
		CreatedAt:     result.OAuthClient.CreatedAt,
		UpdatedAt:     result.OAuthClient.UpdatedAt,
	}
}

// GetOAuthClient retrieves OAuth client information
// @Summary Get OAuth client information
// @Description Get OAuth client information by client ID
// @Tags oauth-clients
// @Produce json
// @Param id path string true "OAuth Client ID" example:"cli_1234567890abcdef"
// @Success 200 {object} GetOAuthClientResponse "OAuth client information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "OAuth client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients/{id} [get]
func (h *Handler) GetOAuthClient(c *gin.Context) {
	ctx := c.Request.Context()

	clientID := c.Param("id")
	if clientID == "" {
		err := merr.New(merr.ErrBadRequest, "client ID is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse client ID
	publicID, err := oauthclientval.ParsePublicID(clientID)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid client ID", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.GetOAuthClientRequest{
		ClientID: publicID,
	}

	result, err := h.oauthClientMgmt.GetOAuthClient(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toGetOAuthClientResponse(result)
	c.JSON(http.StatusOK, response)
}

// GetOAuthClientByAppID retrieves OAuth client by app ID and provider
// @Summary Get OAuth client by app ID and provider
// @Description Get OAuth client information by client app ID and provider
// @Tags oauth-clients
// @Produce json
// @Param client_app_id query string true "Client App ID"
// @Param provider query string true "Provider"
// @Success 200 {object} GetOAuthClientResponse "OAuth client information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "OAuth client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients/by-app [get]
func (h *Handler) GetOAuthClientByAppID(c *gin.Context) {
	ctx := c.Request.Context()

	clientAppIDStr := c.Query("client_app_id")
	providerStr := c.Query("provider")

	if clientAppIDStr == "" {
		err := merr.New(merr.ErrBadRequest, "client_app_id is required", nil)
		_ = c.Error(err)
		return
	}

	if providerStr == "" {
		err := merr.New(merr.ErrBadRequest, "provider is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse client app ID
	clientAppID := sharedval.NewSSAMClientID(clientAppIDStr)

	// Parse provider
	provider, err := sharedval.NewProvider(providerStr)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.GetOAuthClientByAppIDRequest{
		ClientAppID: clientAppID,
		Provider:    provider,
	}

	result, err := h.oauthClientMgmt.GetOAuthClientByAppID(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toGetOAuthClientResponse(result)
	c.JSON(http.StatusOK, response)
}
