package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type SetUserAttributeRequest struct {
	AttributeID string `json:"attribute_id" binding:"required"`
	Value       string `json:"value" binding:"required"`
}

type SetUserAttributeHandler struct {
	service user.SetUserAttributeService
}

func NewSetUserAttributeHandler(service user.SetUserAttributeService) *SetUserAttributeHandler {
	return &SetUserAttributeHandler{
		service: service,
	}
}

func (h *SetUserAttributeHandler) Handle(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	var req SetUserAttributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := user.SetUserAttributeCmd{
		UserID:      appuser.UserInternalID(userID),
		AttributeID: appattr.AttributeInternalID(req.AttributeID),
		Value:       appuser.AttributeValue(req.Value),
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
