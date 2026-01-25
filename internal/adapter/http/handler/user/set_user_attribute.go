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

	var req SetUserAttributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attributeID, err := appattr.NewAttributeInternalID(req.AttributeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute id"})
		return
	}

	value, err := appuser.NewAttributeValue(req.Value)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute value"})
		return
	}

	cmd := user.SetUserAttributeCmd{
		UserID:      userID,
		AttributeID: attributeID,
		Value:       value,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
