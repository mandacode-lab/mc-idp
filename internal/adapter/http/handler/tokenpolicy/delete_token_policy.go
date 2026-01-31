package tokenpolicy

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptokenpolicy "github.com/mandacode-com/mandacode-idp/internal/application/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type DeleteTokenPolicyResponse struct {
	Message string `json:"message"`
}

type DeleteTokenPolicyHandler struct {
	service apptokenpolicy.DeleteTokenPolicyService
}

func NewDeleteTokenPolicyHandler(svc apptokenpolicy.DeleteTokenPolicyService) *DeleteTokenPolicyHandler {
	return &DeleteTokenPolicyHandler{
		service: svc,
	}
}

// Handle deletes a token policy
// @Summary Delete token policy
// @Description Delete a token policy by its ID
// @Tags TokenPolicy
// @Accept json
// @Produce json
// @Param policy_id path string true "Policy ID"
// @Success 200 {object} DeleteTokenPolicyResponse "Token policy deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Token policy not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token-policies/{policy_id} [delete]
func (h *DeleteTokenPolicyHandler) Handle(c *gin.Context) {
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

	cmd := apptokenpolicy.DeleteTokenPolicyCmd{
		PolicyID: policyID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteTokenPolicyResponse{
		Message: "token policy deleted",
	})
}
