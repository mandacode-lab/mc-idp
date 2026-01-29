package signingkey

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appsigningkey "github.com/mandacode-com/mandacode-idp/internal/application/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type GetSigningKeyResponse struct {
	KID       string    `json:"kid"`
	Algorithm string    `json:"algorithm"`
	CreatedAt time.Time `json:"created_at"`
}

type GetSigningKeyHandler struct {
	service appsigningkey.GetSigningKeyService
}

func NewGetSigningKeyHandler(svc appsigningkey.GetSigningKeyService) *GetSigningKeyHandler {
	return &GetSigningKeyHandler{
		service: svc,
	}
}

func (h *GetSigningKeyHandler) Handle(c *gin.Context) {
	keyIDStr := c.Param("key_id")
	if keyIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "key_id is required", nil))
		return
	}

	keyID, err := signingkey.NewKeyID(keyIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid key_id", err))
		return
	}

	cmd := appsigningkey.GetSigningKeyCmd{
		KeyID: keyID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	k := result.Key

	c.JSON(http.StatusOK, GetSigningKeyResponse{
		KID:       k.KID,
		Algorithm: k.Algorithm,
		CreatedAt: k.CreatedAt,
	})
}
