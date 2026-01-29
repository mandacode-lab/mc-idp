package signingkey

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appsigningkey "github.com/mandacode-com/mandacode-idp/internal/application/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type CreateSigningKeyRequest struct {
	Algorithm string `json:"algorithm" binding:"required"`
}

type CreateSigningKeyResponse struct {
	KID       string `json:"kid"`
	Algorithm string `json:"algorithm"`
}

type CreateSigningKeyHandler struct {
	service appsigningkey.CreateSigningKeyService
}

func NewCreateSigningKeyHandler(svc appsigningkey.CreateSigningKeyService) *CreateSigningKeyHandler {
	return &CreateSigningKeyHandler{
		service: svc,
	}
}

func (h *CreateSigningKeyHandler) Handle(c *gin.Context) {
	var req CreateSigningKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	algorithm, err := signingkey.NewKeyAlgorithm(req.Algorithm)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid algorithm", err))
		return
	}

	cmd := appsigningkey.CreateSigningKeyCmd{
		Algorithm: algorithm,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, CreateSigningKeyResponse{
		KID:       result.KeyID.String(),
		Algorithm: req.Algorithm,
	})
}
