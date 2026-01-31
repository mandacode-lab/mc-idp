package tokenpolicy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptokenpolicy "github.com/mandacode-com/mandacode-idp/internal/application/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type ListTokenPoliciesRequest struct {
	PoolID    *string `form:"pool_id"`
	TokenType *string `form:"token_type"`
	Limit     int     `form:"limit" binding:"min=1,max=100"`
	Offset    int     `form:"offset" binding:"min=0"`
}

type ListTokenPoliciesResponse struct {
	Policies []TokenPolicyView `json:"policies"`
}

type TokenPolicyView struct {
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

type ListTokenPoliciesHandler struct {
	service apptokenpolicy.ListTokenPoliciesService
}

func NewListTokenPoliciesHandler(svc apptokenpolicy.ListTokenPoliciesService) *ListTokenPoliciesHandler {
	return &ListTokenPoliciesHandler{
		service: svc,
	}
}

// Handle retrieves a list of token policies
// @Summary List token policies
// @Description Retrieve a list of token policies with optional filtering
// @Tags TokenPolicy
// @Accept json
// @Produce json
// @Param pool_id query string false "Filter token policies by pool ID"
// @Param token_type query string false "Filter token policies by token type"
// @Param limit query int false "Maximum number of token policies to return (default: 20, min: 1, max: 100)"
// @Param offset query int false "Number of token policies to skip (min: 0)"
// @Success 200 {object} ListTokenPoliciesResponse "Token policies retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token-policies [get]
func (h *ListTokenPoliciesHandler) Handle(c *gin.Context) {
	var req ListTokenPoliciesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request parameters", err))
		return
	}

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 20
	}

	cmd := apptokenpolicy.ListTokenPoliciesCmd{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.PoolID != nil {
		poolID := pool.PoolID(*req.PoolID)
		cmd.PoolID = &poolID
	}

	if req.TokenType != nil {
		tokenType, err := tokenpolicy.NewTokenType(*req.TokenType)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid token_type", err))
			return
		}
		cmd.TokenType = &tokenType
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	policies := make([]TokenPolicyView, len(result.Policies))
	for i, p := range result.Policies {
		policies[i] = TokenPolicyView{
			PolicyID:     p.PolicyID,
			PoolID:       p.PoolID,
			Name:         p.Name,
			TokenType:    p.TokenType,
			Audiences:    p.Audiences,
			Duration:     p.Duration,
			CurrentKeyID: p.CurrentKeyID,
			CreatedAt:    p.CreatedAt,
			UpdatedAt:    p.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, ListTokenPoliciesResponse{
		Policies: policies,
	})
}
