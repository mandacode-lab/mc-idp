package router

import (
	"github.com/gin-gonic/gin"
	_ "github.com/mandacode-com/mandacode-idp/docs/mgmt"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/client"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/pool"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/provider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/handler/user"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type MgmtRouterConfig struct {
	// Pool handlers
	GetPool    *pool.GetPoolHandler
	ListPools  *pool.ListPoolsHandler
	CreatePool *pool.CreatePoolHandler
	UpdatePool *pool.UpdatePoolHandler
	DeletePool *pool.DeletePoolHandler

	// Client handlers
	GetClient          *client.GetClientHandler
	ListClients        *client.ListClientsHandler
	CreateClient       *client.CreateClientHandler
	UpdateClient       *client.UpdateClientHandler
	DeleteClient       *client.DeleteClientHandler
	RotateClientSecret *client.RotateClientSecretHandler

	// Provider handlers
	GetProvider    *provider.GetProviderHandler
	ListProviders  *provider.ListProvidersHandler
	UpdateProvider *provider.UpdateProviderHandler
	DeleteProvider *provider.DeleteProviderHandler

	// OIDC Provider handlers
	CreateOIDCProvider *oidc.CreateOIDCProviderHandler
	GetOIDCProvider    *oidc.GetOIDCProviderHandler
	UpdateOIDCProvider *oidc.UpdateOIDCProviderHandler
	DeleteOIDCProvider *oidc.DeleteOIDCProviderHandler

	// SigningKey handlers
	GetSigningKey    *signingkey.GetSigningKeyHandler
	ListSigningKeys  *signingkey.ListSigningKeysHandler
	CreateSigningKey *signingkey.CreateSigningKeyHandler
	DeleteSigningKey *signingkey.DeleteSigningKeyHandler

	// TokenPolicy handlers
	GetTokenPolicy    *tokenpolicy.GetTokenPolicyHandler
	ListTokenPolicies *tokenpolicy.ListTokenPoliciesHandler
	CreateTokenPolicy *tokenpolicy.CreateTokenPolicyHandler
	UpdateTokenPolicy *tokenpolicy.UpdateTokenPolicyHandler
	DeleteTokenPolicy *tokenpolicy.DeleteTokenPolicyHandler

	// PoolProvider handlers
	AddProviderToPool      *poolprovider.AddProviderToPoolHandler
	UpdatePoolProvider     *poolprovider.UpdatePoolProviderHandler
	DeleteProviderFromPool *poolprovider.DeleteProviderFromPoolHandler
	AddClaimDefinition     *poolprovider.AddClaimDefinitionHandler
	RemoveClaimDefinition  *poolprovider.RemoveClaimDefinitionHandler

	// User handlers
	GetUser    *user.GetUserHandler
	ListUsers  *user.ListUsersHandler
	DeleteUser *user.DeleteUserHandler
}

func SetupMgmtRouter(r *gin.Engine, config *MgmtRouterConfig) {
	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1Group := r.Group("/v1")
	{
		// Pool routes
		poolGroup := v1Group.Group("/pools")
		{
			poolGroup.GET("", config.ListPools.Handle)
			poolGroup.POST("", config.CreatePool.Handle)
			poolGroup.GET("/:pool_id", config.GetPool.Handle)
			poolGroup.PUT("/:pool_id", config.UpdatePool.Handle)
			poolGroup.DELETE("/:pool_id", config.DeletePool.Handle)

			// Pool Provider routes (nested under pool)
			poolProviderGroup := poolGroup.Group("/:pool_id/providers")
			{
				poolProviderGroup.POST("", config.AddProviderToPool.Handle)
				poolProviderGroup.PUT("/:provider_id", config.UpdatePoolProvider.Handle)
				poolProviderGroup.DELETE("/:provider_id", config.DeleteProviderFromPool.Handle)

				// Claim definitions (nested under pool provider)
				claimGroup := poolProviderGroup.Group("/:provider_id/claims")
				{
					claimGroup.POST("", config.AddClaimDefinition.Handle)
					claimGroup.DELETE("/:claim_key", config.RemoveClaimDefinition.Handle)
				}
			}
		}

		// Client routes
		clientGroup := v1Group.Group("/clients")
		{
			clientGroup.GET("", config.ListClients.Handle)
			clientGroup.POST("", config.CreateClient.Handle)
			clientGroup.GET("/:client_id", config.GetClient.Handle)
			clientGroup.PUT("/:client_id", config.UpdateClient.Handle)
			clientGroup.DELETE("/:client_id", config.DeleteClient.Handle)
			clientGroup.POST("/:client_id/rotate-secret", config.RotateClientSecret.Handle)
		}

		// Provider routes
		providerGroup := v1Group.Group("/providers")
		{
			providerGroup.GET("", config.ListProviders.Handle)
			providerGroup.GET("/:provider_id", config.GetProvider.Handle)
			providerGroup.PUT("/:provider_id", config.UpdateProvider.Handle)
			providerGroup.DELETE("/:provider_id", config.DeleteProvider.Handle)
		}

		// OIDC Provider routes
		oidcGroup := v1Group.Group("/oidc-providers")
		{
			oidcGroup.POST("", config.CreateOIDCProvider.Handle)
			oidcGroup.GET("/:provider_id", config.GetOIDCProvider.Handle)
			oidcGroup.PUT("/:provider_id", config.UpdateOIDCProvider.Handle)
			oidcGroup.DELETE("/:provider_id", config.DeleteOIDCProvider.Handle)
		}

		// SigningKey routes
		signingKeyGroup := v1Group.Group("/signing-keys")
		{
			signingKeyGroup.GET("", config.ListSigningKeys.Handle)
			signingKeyGroup.POST("", config.CreateSigningKey.Handle)
			signingKeyGroup.GET("/:key_id", config.GetSigningKey.Handle)
			signingKeyGroup.DELETE("/:key_id", config.DeleteSigningKey.Handle)
		}

		// TokenPolicy routes
		tokenPolicyGroup := v1Group.Group("/token-policies")
		{
			tokenPolicyGroup.GET("", config.ListTokenPolicies.Handle)
			tokenPolicyGroup.POST("", config.CreateTokenPolicy.Handle)
			tokenPolicyGroup.GET("/:policy_id", config.GetTokenPolicy.Handle)
			tokenPolicyGroup.PUT("/:policy_id", config.UpdateTokenPolicy.Handle)
			tokenPolicyGroup.DELETE("/:policy_id", config.DeleteTokenPolicy.Handle)
		}

		// User routes
		userGroup := v1Group.Group("/users")
		{
			userGroup.GET("", config.ListUsers.Handle)
			userGroup.GET("/:subject", config.GetUser.Handle)
			userGroup.DELETE("/:subject", config.DeleteUser.Handle)
		}
	}
}
