package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/pool"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreatePoolRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Issuer      string `json:"issuer" binding:"required"`
}

type CreatePoolResponse struct {
	Pool PoolView `json:"pool"`
}

type CreatePoolHandler struct {
	service pool.CreatePoolService
}

func NewCreatePoolHandler(service pool.CreatePoolService) *CreatePoolHandler {
	return &CreatePoolHandler{
		service: service,
	}
}

func (h *CreatePoolHandler) Handle(c *gin.Context) {
	var req CreatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name, err := apppool.NewPoolName(req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	description, err := apppool.NewPoolDescription(req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	issuer, err := apppool.NewIssuer(req.Issuer)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := pool.CreatePoolCmd{
		Name:        name,
		Description: description,
		Issuer:      issuer,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, CreatePoolResponse{
		Pool: NewPoolFromApplication(result.Pool),
	})
}
