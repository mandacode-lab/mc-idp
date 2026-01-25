package attr

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/attr"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type CreateAttributeRequest struct {
	Name     string `json:"name" binding:"required"`
	DataType string `json:"data_type" binding:"required, oneof=STRING INT FLOAT BOOLEAN"`
	System   bool   `json:"system"`
}

type CreateAttributeResponse struct {
	Attribute AttributeView `json:"attribute"`
}

type CreateAttributeHandler struct {
	service attr.CreateAttributeService
}

func NewCreateAttributeHandler(service attr.CreateAttributeService) *CreateAttributeHandler {
	return &CreateAttributeHandler{
		service: service,
	}
}

func (h *CreateAttributeHandler) Handle(c *gin.Context) {
	var req CreateAttributeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name, err := appattr.NewAttributeName(req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dataType, err := appattr.NewAttributeDataType(req.DataType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := attr.CreateAttributeCmd{
		Name:     name,
		DataType: dataType,
		System:   req.System,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, CreateAttributeResponse{
		Attribute: NewAttributeFromApplication(result.Attribute),
	})
}
