package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type RemoveUserAttributeRequest struct {
	AttributeID string `json:"attribute_id" binding:"required"`
}

type RemoveUserAttributeHandler struct {
	service user.RemoveUserAttributeService
}

func NewRemoveUserAttributeHandler(service user.RemoveUserAttributeService) *RemoveUserAttributeHandler {
	return &RemoveUserAttributeHandler{
		service: service,
	}
}

func (h *RemoveUserAttributeHandler) Handle(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	var req RemoveUserAttributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := user.RemoveUserAttributeCmd{
		UserID:      appuser.UserInternalID(userID),
		AttributeID: appattr.AttributeInternalID(req.AttributeID),
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
