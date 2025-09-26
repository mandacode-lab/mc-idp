package identifyuser

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type IdentifyByCodeRequest struct {
	Provider        string `json:"provider" binding:"required" example:"google"`
	OAuthCode       string `json:"oauth_code" binding:"required" example:"auth_code_from_provider"`
	State           string `json:"state" binding:"required" example:"random_state_string"`
	ClientAppID     string `json:"client_app_id" binding:"required" example:"app_1234567890abcdef"`
	ClientAppSecret string `json:"client_app_secret" binding:"required" example:"secret_xyz789abc123def456"`
}

type UserIdentityResponse struct {
	UserID    string         `json:"user_id" example:"usr_1234567890abcdef"`
	Nickname  string         `json:"nickname" example:"john_doe"`
	Email     string         `json:"email" example:"john@example.com"`
	Provider  string         `json:"provider" example:"google"`
	CreatedAt time.Time      `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time      `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	RawData   map[string]any `json:"raw_data,omitempty"`
}

func toUserIdentityResponse(result *in.UserIdentityResult) *UserIdentityResponse {
	return &UserIdentityResponse{
		UserID:    result.UserInfo.UserID.String(),
		Nickname:  result.UserInfo.Nickname,
		Email:     result.UserInfo.Email,
		Provider:  result.UserInfo.Provider.String(),
		CreatedAt: result.UserInfo.CreatedAt,
		UpdatedAt: result.UserInfo.UpdatedAt,
		RawData:   result.RawData,
	}
}

// IdentifyByCode identifies user by OAuth authorization code
// @Summary Identify user by OAuth code
// @Description Identify user using OAuth authorization code from provider
// @Tags auth
// @Accept json
// @Produce json
// @Param request body IdentifyByCodeRequest true "Identity by code request"
// @Success 200 {object} UserIdentityResponse "User identity information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 401 {object} merrmid.ErrorResponse "Authentication failed"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /auth/code [post]
func (h *Handler) IdentifyByCode(c *gin.Context) {
	ctx := c.Request.Context()

	var req IdentifyByCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	// Parse provider
	provider, err := sharedval.NewProvider(req.Provider)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	// Parse client app ID
	clientAppID := sharedval.NewSSAMClientID(req.ClientAppID)

	usecaseReq := &in.IdentifyByCodeRequest{
		Provider:        provider,
		OAuthCode:       req.OAuthCode,
		State:           req.State,
		ClientAppID:     clientAppID,
		ClientAppSecret: []byte(req.ClientAppSecret),
	}

	result, err := h.identifyUser.IdentifyByCode(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toUserIdentityResponse(result)
	c.JSON(http.StatusOK, response)
}

