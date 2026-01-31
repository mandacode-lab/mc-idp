package router

import (
	"github.com/gin-gonic/gin"
	_ "github.com/mandacode-com/mandacode-idp/docs/auth"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/oidcauth"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/token"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type AuthRouterConfig struct {
	// Token handlers
	RefreshToken *token.RefreshTokenHandler

	// OIDC Auth handlers
	InitOIDCAuth     *oidcauth.InitOIDCAuthHandler
	CompleteOIDCAuth *oidcauth.CompleteOIDCAuthHandler

	// JWK handlers
	GetJWKSet *jwk.GetJWKSetHandler
}

func SetupAuthRouter(r *gin.Engine, config *AuthRouterConfig) {
	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1Group := r.Group("/v1")
	{
		// Token routes
		tokenGroup := v1Group.Group("/token")
		{
			tokenGroup.POST("/refresh", config.RefreshToken.Handle)
		}

		// OIDC Auth routes
		oidcAuthGroup := v1Group.Group("/oidc")
		{
			oidcAuthGroup.POST("/init", config.InitOIDCAuth.Handle)
			oidcAuthGroup.POST("/complete", config.CompleteOIDCAuth.Handle)
		}

		// JWKS route - public endpoint
		v1Group.GET("/jwks/:pool_id", config.GetJWKSet.Handle)
	}
}
