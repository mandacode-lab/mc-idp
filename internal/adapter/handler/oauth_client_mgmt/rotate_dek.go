package oauthclientmgmt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type RotateDekResponse struct {
	ID            string    `json:"id" example:"cli_1234567890abcdef"`
	ClientAppID   string    `json:"client_app_id" example:"app_1234567890abcdef"`
	Provider      string    `json:"provider" example:"google"`
	OAuthClientID string    `json:"oauth_client_id" example:"google_client_id"`
	RedirectURI   string    `json:"redirect_uri" example:"https://example.com/callback"`
	Scopes        []string  `json:"scopes" example:"email,profile"`
	CreatedAt     time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt     time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toRotateDekResponse(result *in.OAuthClientResponse) *RotateDekResponse {
	return &RotateDekResponse{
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

// RotateDek rotates the data encryption key for OAuth client
// @Summary Rotate DEK for OAuth client
// @Description Rotate the data encryption key for OAuth client secret encryption
// @Tags oauth-clients
// @Produce json
// @Param id path string true "OAuth Client ID" example:"cli_1234567890abcdef"
// @Success 200 {object} RotateDekResponse "OAuth client with rotated DEK"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "OAuth client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients/{id}/rotate-dek [post]
func (h *Handler) RotateDek(c *gin.Context) {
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

	usecaseReq := &in.RotateDekRequest{
		ClientID: publicID,
	}

	result, err := h.oauthClientMgmt.RotateDek(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toRotateDekResponse(result)
	c.JSON(http.StatusOK, response)
}
