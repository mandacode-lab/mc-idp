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

// Handle retrieves a signing key by ID
// @Summary Get signing key
// @Description Retrieve a signing key by its ID
// @Tags SigningKey
// @Accept json
// @Produce json
// @Param key_id path string true "Key ID"
// @Success 200 {object} GetSigningKeyResponse "Signing key retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Signing key not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/signing-keys/{key_id} [get]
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
