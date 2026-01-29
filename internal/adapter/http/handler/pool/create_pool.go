package pool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreatePoolRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Issuer      string `json:"issuer" binding:"required"`
}

type CreatePoolResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Issuer      string    `json:"issuer"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreatePoolHandler struct {
	service apppool.CreatePoolService
}

func NewCreatePoolHandler(svc apppool.CreatePoolService) *CreatePoolHandler {
	return &CreatePoolHandler{
		service: svc,
	}
}

func (h *CreatePoolHandler) Handle(c *gin.Context) {
	var req CreatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	name, err := pool.NewPoolName(req.Name)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool name", err))
		return
	}

	description, err := pool.NewPoolDescription(req.Description)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool description", err))
		return
	}

	issuer, err := pool.NewIssuer(req.Issuer)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool issuer", err))
		return
	}

	cmd := apppool.CreatePoolCmd{
		Name:        name,
		Description: description,
		Issuer:      issuer,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Pool

	c.JSON(http.StatusCreated, CreatePoolResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Issuer:      p.Issuer,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	})
}
