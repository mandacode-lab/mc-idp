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
	userIDStr := c.Param("id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	userID, err := appuser.NewUserInternalID(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req RemoveUserAttributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attributeID, err := appattr.NewAttributeInternalID(req.AttributeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute id"})
		return
	}

	cmd := user.RemoveUserAttributeCmd{
		UserID:      userID,
		AttributeID: attributeID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
