package jwks

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/jwk"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type JWK struct {
	KID       string `json:"kid"`
	Algorithm string `json:"alg"`
	Type      string `json:"kty"`
	Use       string `json:"use"`
	PublicKey string `json:"n,omitempty"`
	Exponent  string `json:"e,omitempty"`
	X         string `json:"x,omitempty"`
	Y         string `json:"y,omitempty"`
	Curve     string `json:"crv,omitempty"`
}

type JWKSetResponse struct {
	Keys []JWK `json:"keys"`
}

type JWKSHandler struct {
	service jwk.GetJWKSetService
}

func NewJWKSHandler(service jwk.GetJWKSetService) *JWKSHandler {
	return &JWKSHandler{
		service: service,
	}
}

func (h *JWKSHandler) Handle(c *gin.Context) {
	poolIDStr := c.Query("pool_id")
	if poolIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pool_id is required"})
		return
	}

	poolID, err := apppool.NewPoolID(poolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
		return
	}

	cmd := jwk.GetJWKSetCmd{
		PoolID: poolID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	jwks := make([]JWK, len(result.Keys))
	for i, key := range result.Keys {
		jwks[i] = JWK{
			KID:       key.Kid.String(),
			Algorithm: key.Alg.String(),
			Type:      key.Kty,
			Use:       key.Use,
			PublicKey: key.N,
			Exponent:  key.E,
			X:         key.X,
			Y:         key.Y,
			Curve:     key.Crv,
		}
	}

	c.JSON(http.StatusOK, JWKSetResponse{
		Keys: jwks,
	})
}
