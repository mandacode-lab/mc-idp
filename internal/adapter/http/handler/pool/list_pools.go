package pool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
)

type ListPoolsRequest struct {
	NameContains *string `form:"name_contains"`
	Limit        int     `form:"limit" binding:"min=1,max=100"`
	Offset       int     `form:"offset" binding:"min=0"`
}

type ListPoolsResponse struct {
	Pools []PoolView `json:"pools"`
}

type PoolView struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Issuer      string    `json:"issuer"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListPoolsHandler struct {
	service apppool.ListPoolsService
}

func NewListPoolsHandler(svc apppool.ListPoolsService) *ListPoolsHandler {
	return &ListPoolsHandler{
		service: svc,
	}
}

// Handle retrieves a list of pools
// @Summary List pools
// @Description Retrieve a list of pools with optional filtering
// @Tags Pool
// @Accept json
// @Produce json
// @Param name_contains query string false "Filter pools by name containing this string"
// @Param limit query int false "Maximum number of pools to return (default: 20, min: 1, max: 100)"
// @Param offset query int false "Number of pools to skip (min: 0)"
// @Success 200 {object} ListPoolsResponse "Pools retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools [get]
func (h *ListPoolsHandler) Handle(c *gin.Context) {
	var req ListPoolsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request parameters", err))
		return
	}

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 20
	}

	cmd := apppool.ListPoolsCmd{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.NameContains != nil {
		cmd.NameContains = req.NameContains
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	pools := make([]PoolView, len(result.Pools))
	for i, p := range result.Pools {
		pools[i] = PoolView{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Issuer:      p.Issuer,
			CreatedAt:   p.CreatedAt,
			UpdatedAt:   p.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, ListPoolsResponse{
		Pools: pools,
	})
}
