package signingkey

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appsigningkey "github.com/mandacode-com/mandacode-idp/internal/application/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type DeleteSigningKeyResponse struct {
	Message string `json:"message"`
}

type DeleteSigningKeyHandler struct {
	service appsigningkey.DeleteSigningKeyService
}

func NewDeleteSigningKeyHandler(svc appsigningkey.DeleteSigningKeyService) *DeleteSigningKeyHandler {
	return &DeleteSigningKeyHandler{
		service: svc,
	}
}

// Handle deletes a signing key
// @Summary Delete signing key
// @Description Delete a signing key by its ID
// @Tags SigningKey
// @Accept json
// @Produce json
// @Param key_id path string true "Key ID"
// @Success 200 {object} DeleteSigningKeyResponse "Signing key deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Signing key not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/signing-keys/{key_id} [delete]
func (h *DeleteSigningKeyHandler) Handle(c *gin.Context) {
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

	cmd := appsigningkey.DeleteSigningKeyCmd{
		KeyID: keyID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteSigningKeyResponse{
		Message: "signing key deleted",
	})
}
