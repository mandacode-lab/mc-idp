package attr

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/attr"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type GetAttributeResponse struct {
	Attribute AttributeView `json:"attribute"`
}

type GetAttributeHandler struct {
	service attr.GetAttributeService
}

func NewGetAttributeHandler(service attr.GetAttributeService) *GetAttributeHandler {
	return &GetAttributeHandler{
		service: service,
	}
}

func (h *GetAttributeHandler) Handle(c *gin.Context) {
	attributeIDStr := c.Param("id")
	if attributeIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "attribute id is required"})
		return
	}

	attributeID, err := appattr.NewAttributeID(attributeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute id"})
		return
	}

	cmd := attr.GetAttributeCmd{
		AttributeID: attributeID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetAttributeResponse{
		Attribute: NewAttributeFromApplication(result.Attribute),
	})
}
