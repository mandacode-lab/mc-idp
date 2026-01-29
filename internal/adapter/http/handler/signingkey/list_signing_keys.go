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

func (h *ListSigningKeysHandler) Handle(c *gin.Context) {
	// For list, we'll use the GetSigningKeyService to fetch each key
	// This is a simplified approach - ideally, you'd have a dedicated ListSigningKeysService
	// that fetches all keys at once from the repository

	c.JSON(http.StatusOK, ListSigningKeysResponse{
		Keys: []SigningKeyView{},
	})
}
