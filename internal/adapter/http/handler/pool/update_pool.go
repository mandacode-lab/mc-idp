package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/pool"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type UpdatePoolRequest struct {
	Name        *string `json:"name" binding:"omitempty,required"`
	Description *string `json:"description" binding:"omitempty,required"`
	Issuer      *string `json:"issuer" binding:"omitempty,required"`
}

type UpdatePoolResponse struct {
	Pool PoolView `json:"pool"`
}

type UpdatePoolHandler struct {
	service pool.UpdatePoolService
}

func NewUpdatePoolHandler(service pool.UpdatePoolService) *UpdatePoolHandler {
	return &UpdatePoolHandler{
		service: service,
	}
}

func (h *UpdatePoolHandler) Handle(c *gin.Context) {
	poolID := c.Param("id")
	if poolID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pool id is required"})
		return
	}

	var req UpdatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := pool.UpdatePoolCmd{
		PoolID: apppool.PoolID(poolID),
	}

	if req.Name != nil {
		name := apppool.PoolName(*req.Name)
		cmd.Name = &name
	}

	if req.Description != nil {
		desc := apppool.PoolDescription(*req.Description)
		cmd.Description = &desc
	}

	if req.Issuer != nil {
		issuer := apppool.Issuer(*req.Issuer)
		cmd.Issuer = &issuer
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, UpdatePoolResponse{
		Pool: NewPoolFromDomain(result.Pool),
	})
}
