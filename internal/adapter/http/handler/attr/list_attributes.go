package attr

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/attr"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type ListAttributesQuery struct {
	NameContains *string `form:"name_contains"`
	DataType     *string `form:"data_type"`
	Limit        *int    `form:"limit" binding:"omitempty,min=1"`
	Offset       *int    `form:"offset" binding:"omitempty,min=0"`
}

type ListAttributesResponse struct {
	Attributes []AttributeView `json:"attributes"`
}

type ListAttributesHandler struct {
	service attr.ListAttributesService
}

func NewListAttributesHandler(service attr.ListAttributesService) *ListAttributesHandler {
	return &ListAttributesHandler{
		service: service,
	}
}

func (h *ListAttributesHandler) Handle(c *gin.Context) {
	var query ListAttributesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values
	limit := 20
	offset := 0

	if query.Limit != nil {
		limit = *query.Limit
	}
	if query.Offset != nil {
		offset = *query.Offset
	}

	cmd := attr.ListAttributesCmd{
		NameContains: query.NameContains,
		Limit:        limit,
		Offset:       offset,
	}

	if query.DataType != nil && *query.DataType != "" {
		dataType, err := appattr.NewAttributeDataType(*query.DataType)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		cmd.DataType = &dataType
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	attributes := make([]AttributeView, len(result.Attributes))
	for i, a := range result.Attributes {
		attributes[i] = NewAttributeFromApplication(a)
	}

	c.JSON(http.StatusOK, ListAttributesResponse{
		Attributes: attributes,
	})
}
