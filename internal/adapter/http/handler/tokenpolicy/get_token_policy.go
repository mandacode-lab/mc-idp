package tokenpolicy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptokenpolicy "github.com/mandacode-com/mandacode-idp/internal/application/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type GetTokenPolicyResponse struct {
	PolicyID     string    `json:"policy_id"`
	PoolID       string    `json:"pool_id"`
	Name         string    `json:"name"`
	TokenType    string    `json:"token_type"`
	Audiences    []string  `json:"audiences"`
	Duration     int64     `json:"duration"` // Duration in seconds
	CurrentKeyID string    `json:"current_key_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GetTokenPolicyHandler struct {
	service apptokenpolicy.GetTokenPolicyService
}

func NewGetTokenPolicyHandler(svc apptokenpolicy.GetTokenPolicyService) *GetTokenPolicyHandler {
	return &GetTokenPolicyHandler{
		service: svc,
	}
}

// Handle retrieves a token policy by ID
// @Summary Get token policy
// @Description Retrieve a token policy by its ID
// @Tags TokenPolicy
// @Accept json
// @Produce json
// @Param policy_id path string true "Policy ID"
// @Success 200 {object} GetTokenPolicyResponse "Token policy retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Token policy not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token-policies/{policy_id} [get]
func (h *GetTokenPolicyHandler) Handle(c *gin.Context) {
	policyIDStr := c.Param("policy_id")
	if policyIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "policy_id is required", nil))
		return
	}

	policyID, err := tokenpolicy.NewTokenPolicyID(policyIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid policy_id", err))
		return
	}

	cmd := apptokenpolicy.GetTokenPolicyCmd{
		PolicyID: policyID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Policy

	c.JSON(http.StatusOK, GetTokenPolicyResponse{
		PolicyID:     p.PolicyID,
		PoolID:       p.PoolID,
		Name:         p.Name,
		TokenType:    p.TokenType,
		Audiences:    p.Audiences,
		Duration:     p.Duration,
		CurrentKeyID: p.CurrentKeyID,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	})
}
