package tokenpolicy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptokenpolicy "github.com/mandacode-com/mandacode-idp/internal/application/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type CreateTokenPolicyRequest struct {
	PoolID    string   `json:"pool_id" binding:"required"`
	Name      string   `json:"name" binding:"required"`
	TokenType string   `json:"token_type" binding:"required"`
	Audiences []string `json:"audiences" binding:"required"`
	Duration  int64    `json:"duration" binding:"required"` // Duration in seconds
	KeyID     string   `json:"key_id" binding:"required"`
}

type CreateTokenPolicyResponse struct {
	PolicyID string `json:"policy_id"`
}

type CreateTokenPolicyHandler struct {
	service apptokenpolicy.CreateTokenPolicyService
}

func NewCreateTokenPolicyHandler(svc apptokenpolicy.CreateTokenPolicyService) *CreateTokenPolicyHandler {
	return &CreateTokenPolicyHandler{
		service: svc,
	}
}

// Handle creates a new token policy
// @Summary Create token policy
// @Description Create a new token policy with the specified configuration
// @Tags TokenPolicy
// @Accept json
// @Produce json
// @Param request body CreateTokenPolicyRequest true "Create token policy request"
// @Success 201 {object} CreateTokenPolicyResponse "Token policy created successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token-policies [post]
func (h *CreateTokenPolicyHandler) Handle(c *gin.Context) {
	var req CreateTokenPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	poolID := pool.PoolID(req.PoolID)

	name, err := tokenpolicy.NewTokenPolicyName(req.Name)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid policy name", err))
		return
	}

	tokenType, err := tokenpolicy.NewTokenType(req.TokenType)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid token type", err))
		return
	}

	audiences := make([]tokenpolicy.Audience, len(req.Audiences))
	for i, a := range req.Audiences {
		aud, err := tokenpolicy.NewAudience(a)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid audience", err))
			return
		}
		audiences[i] = aud
	}

	duration := time.Duration(req.Duration) * time.Second

	keyID, err := signingkey.NewKeyID(req.KeyID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid key_id", err))
		return
	}

	cmd := apptokenpolicy.CreateTokenPolicyCmd{
		PoolID:    poolID,
		Name:      name,
		TokenType: tokenType,
		Audiences: audiences,
		Duration:  duration,
		KeyID:     keyID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, CreateTokenPolicyResponse{
		PolicyID: result.PolicyID.String(),
	})
}
