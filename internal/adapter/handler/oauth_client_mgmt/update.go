package oauthclientmgmt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type UpdateOAuthClientRequest struct {
	OAuthSecret *string  `json:"oauth_secret,omitempty"`
	RedirectURI *string  `json:"redirect_uri,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

type UpdateOAuthClientResponse struct {
	ID            string    `json:"id" example:"cli_1234567890abcdef"`
	ClientAppID   string    `json:"client_app_id" example:"app_1234567890abcdef"`
	Provider      string    `json:"provider" example:"google"`
	OAuthClientID string    `json:"oauth_client_id" example:"google_client_id"`
	RedirectURI   string    `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes        []string  `json:"scopes" example:"email,profile"`
	CreatedAt     time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt     time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toUpdateOAuthClientResponse(result *in.OAuthClientResponse) *UpdateOAuthClientResponse {
	return &UpdateOAuthClientResponse{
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

// UpdateOAuthClient updates OAuth client information
// @Summary Update OAuth client information
// @Description Update OAuth client's secret, redirect URI, and/or scopes
// @Tags oauth-clients
// @Accept json
// @Produce json
// @Param id path string true "OAuth Client ID" example:"cli_1234567890abcdef"
// @Param request body UpdateOAuthClientRequest true "OAuth client update request"
// @Success 200 {object} UpdateOAuthClientResponse "Updated OAuth client information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "OAuth client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients/{id} [put]
func (h *Handler) UpdateOAuthClient(c *gin.Context) {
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

	var req UpdateOAuthClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.UpdateOAuthClientRequest{
		ClientID:    publicID,
		OAuthSecret: req.OAuthSecret,
		RedirectURI: req.RedirectURI,
		Scopes:      req.Scopes,
	}

	result, err := h.oauthClientMgmt.UpdateOAuthClient(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toUpdateOAuthClientResponse(result)
	c.JSON(http.StatusOK, response)
}
