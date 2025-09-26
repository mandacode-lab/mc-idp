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

type CreateOAuthClientRequest struct {
	ClientAppID   string   `json:"client_app_id" binding:"required" example:"app_1234567890abcdef"`
	Provider      string   `json:"provider" binding:"required" example:"google"`
	OAuthClientID string   `json:"oauth_client_id" binding:"required" example:"google_client_id"`
	OAuthSecret   string   `json:"oauth_secret" binding:"required" example:"google_client_secret"`
	RedirectURI   string   `json:"redirect_uri" binding:"required" example:"https://example.com/callback"`
	Scopes        []string `json:"scopes" binding:"required" example:"email,profile"`
}

type CreateOAuthClientResponse struct {
	ID            string    `json:"id" example:"cli_1234567890abcdef"`
	ClientAppID   string    `json:"client_app_id" example:"app_1234567890abcdef"`
	Provider      string    `json:"provider" example:"google"`
	OAuthClientID string    `json:"oauth_client_id" example:"google_client_id"`
	RedirectURI   string    `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes        []string  `json:"scopes" example:"email,profile"`
	CreatedAt     time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt     time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toCreateOAuthClientResponse(result *in.OAuthClientResponse) *CreateOAuthClientResponse {
	return &CreateOAuthClientResponse{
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

// CreateOAuthClient creates a new OAuth client
// @Summary Create a new OAuth client
// @Description Create a new OAuth client configuration for a provider
// @Tags oauth-clients
// @Accept json
// @Produce json
// @Param request body CreateOAuthClientRequest true "OAuth client creation request"
// @Success 201 {object} CreateOAuthClientResponse "Created OAuth client"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients [post]
func (h *Handler) CreateOAuthClient(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateOAuthClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	// Parse client app ID
	clientAppID := sharedval.NewSSAMClientID(req.ClientAppID)

	// Parse provider
	provider, err := sharedval.NewProvider(req.Provider)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	// Parse OAuth client ID
	oauthClientID := oauthclientval.NewOAuthClientID(req.OAuthClientID)

	usecaseReq := &in.CreateOAuthClientRequest{
		ClientAppID:   clientAppID,
		Provider:      provider,
		OAuthClientID: oauthClientID,
		OAuthSecret:   req.OAuthSecret,
		RedirectURI:   req.RedirectURI,
		Scopes:        req.Scopes,
	}

	result, err := h.oauthClientMgmt.CreateOAuthClient(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toCreateOAuthClientResponse(result)
	c.JSON(http.StatusCreated, response)
}
