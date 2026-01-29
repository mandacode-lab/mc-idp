package jwk

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appjwk "github.com/mandacode-com/mandacode-idp/internal/application/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type JWKResponse struct {
	KID       string `json:"kid"`
	Algorithm string `json:"alg"`
	Type      string `json:"kty"`
	Use       string `json:"use"`
	N         string `json:"n,omitempty"`
	E         string `json:"e,omitempty"`
	X         string `json:"x,omitempty"`
	Y         string `json:"y,omitempty"`
	Crv       string `json:"crv,omitempty"`
}

type JWKSetResponse struct {
	Keys []JWKResponse `json:"keys"`
}

type GetJWKSetHandler struct {
	service appjwk.GetJWKSetService
}

func NewGetJWKSetHandler(svc appjwk.GetJWKSetService) *GetJWKSetHandler {
	return &GetJWKSetHandler{
		service: svc,
	}
}

func (h *GetJWKSetHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("pool_id")
	if poolIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "pool_id is required", nil))
		return
	}

	poolID := pool.PoolID(poolIDStr)

	cmd := appjwk.GetJWKSetCmd{
		PoolID: poolID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	keys := make([]JWKResponse, len(result.Keys))
	for i, k := range result.Keys {
		keys[i] = JWKResponse{
			KID:       k.Kid.String(),
			Algorithm: k.Alg.String(),
			Type:      k.Kty,
			Use:       k.Use,
			N:         k.N,
			E:         k.E,
			X:         k.X,
			Y:         k.Y,
			Crv:       k.Crv,
		}
	}

	c.JSON(http.StatusOK, JWKSetResponse{
		Keys: keys,
	})
}
