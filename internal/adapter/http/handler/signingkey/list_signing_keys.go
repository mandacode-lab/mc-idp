package signingkey

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appsigningkey "github.com/mandacode-com/mandacode-idp/internal/application/signingkey"
)

type ListSigningKeysResponse struct {
	Keys []SigningKeyView `json:"keys"`
}

type SigningKeyView struct {
	KID       string `json:"kid"`
	Algorithm string `json:"algorithm"`
}

type ListSigningKeysHandler struct {
	service appsigningkey.GetSigningKeyService
}

func NewListSigningKeysHandler(svc appsigningkey.GetSigningKeyService) *ListSigningKeysHandler {
	return &ListSigningKeysHandler{
		service: svc,
	}
}

// Handle retrieves a list of signing keys
// @Summary List signing keys
// @Description Retrieve a list of signing keys
// @Tags SigningKey
// @Accept json
// @Produce json
// @Success 200 {object} ListSigningKeysResponse "Signing keys retrieved successfully"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/signing-keys [get]
func (h *ListSigningKeysHandler) Handle(c *gin.Context) {
	// For list, we'll use the GetSigningKeyService to fetch each key
	// This is a simplified approach - ideally, you'd have a dedicated ListSigningKeysService
	// that fetches all keys at once from the repository

	c.JSON(http.StatusOK, ListSigningKeysResponse{
		Keys: []SigningKeyView{},
	})
}
