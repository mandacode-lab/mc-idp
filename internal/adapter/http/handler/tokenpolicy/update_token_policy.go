package tokenpolicy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptokenpolicy "github.com/mandacode-com/mandacode-idp/internal/application/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type UpdateTokenPolicyRequest struct {
	Name      *string   `json:"name"`
	Audiences *[]string `json:"audiences"`
	Duration  *int64    `json:"duration"` // Duration in seconds
	KeyID     *string   `json:"key_id"`
}

type UpdateTokenPolicyResponse struct {
	Message string `json:"message"`
}

type UpdateTokenPolicyHandler struct {
	service apptokenpolicy.UpdateTokenPolicyService
}

func NewUpdateTokenPolicyHandler(svc apptokenpolicy.UpdateTokenPolicyService) *UpdateTokenPolicyHandler {
	return &UpdateTokenPolicyHandler{
		service: svc,
	}
}

// Handle updates an existing token policy
// @Summary Update token policy
// @Description Update an existing token policy with new configuration
// @Tags TokenPolicy
// @Accept json
// @Produce json
// @Param policy_id path string true "Policy ID"
// @Param request body UpdateTokenPolicyRequest true "Update token policy request"
// @Success 200 {object} UpdateTokenPolicyResponse "Token policy updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Token policy not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token-policies/{policy_id} [put]
func (h *UpdateTokenPolicyHandler) Handle(c *gin.Context) {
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

	var req UpdateTokenPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := apptokenpolicy.UpdateTokenPolicyCmd{
		PolicyID: policyID,
	}

	if req.Name != nil {
		name, err := tokenpolicy.NewTokenPolicyName(*req.Name)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid policy name", err))
			return
		}
		cmd.Name = &name
	}

	if req.Audiences != nil {
		audiences := make([]tokenpolicy.Audience, len(*req.Audiences))
		for i, a := range *req.Audiences {
			aud, err := tokenpolicy.NewAudience(a)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid audience", err))
				return
			}
			audiences[i] = aud
		}
		cmd.Audiences = &audiences
	}

	if req.KeyID != nil {
		keyID, err := signingkey.NewKeyID(*req.KeyID)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid key_id", err))
			return
		}
		cmd.KeyID = &keyID
	}

	if req.Duration != nil {
		duration := time.Duration(*req.Duration) * time.Second
		cmd.Duration = &duration
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, UpdateTokenPolicyResponse{
		Message: "token policy updated",
	})
}
