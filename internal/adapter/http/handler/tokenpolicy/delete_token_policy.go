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
