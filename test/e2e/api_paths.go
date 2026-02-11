package e2e

import "fmt"

// API Path Templates (for reference)
const (
	HealthPath = "/health"

	PoolsPath                = "/v1/pools"
	ClientsPath              = "/v1/clients"
	ProvidersPath            = "/v1/providers"
	SigningKeysPath          = "/v1/signing-keys"
	TokenPoliciesPath        = "/v1/token-policies"
	UsersPath                = "/v1/users"
	TokenRefreshPath         = "/v1/token/refresh"
	OIDCInitPath             = "/v1/oidc/init"
	OIDCCompletePath         = "/v1/oidc/complete"
	AdminOAuth2AuthorizePath = "/v1/admin/oauth2/authorize"
	AdminOAuth2CallbackPath  = "/v1/admin/oauth2/callback"
)

// Dynamic Path Builders
func PoolPath(id string) string {
	return fmt.Sprintf("%s/%s", PoolsPath, id)
}

func ClientPath(id string) string {
	return fmt.Sprintf("%s/%s", ClientsPath, id)
}

func ClientRotateSecretPath(id string) string {
	return fmt.Sprintf("%s/%s/rotate-secret", ClientsPath, id)
}

func ProviderPath(id string) string {
	return fmt.Sprintf("%s/%s", ProvidersPath, id)
}

func PoolProviderPath(poolID, providerID string) string {
	return fmt.Sprintf("%s/%s/providers/%s", PoolsPath, poolID, providerID)
}

func PoolProvidersPath(poolID string) string {
	return fmt.Sprintf("%s/%s/providers", PoolsPath, poolID)
}

func PoolProviderClaimsPath(poolID, providerID string) string {
	return fmt.Sprintf("%s/%s/providers/%s/claims", PoolsPath, poolID, providerID)
}

func PoolProviderClaimPath(poolID, providerID, claimKey string) string {
	return fmt.Sprintf("%s/%s/providers/%s/claims/%s", PoolsPath, poolID, providerID, claimKey)
}

func SigningKeyPath(id string) string {
	return fmt.Sprintf("%s/%s", SigningKeysPath, id)
}

func TokenPolicyPath(id string) string {
	return fmt.Sprintf("%s/%s", TokenPoliciesPath, id)
}

func UserPath(subject string) string {
	return fmt.Sprintf("%s/%s", UsersPath, subject)
}

func JWKSPath(poolID string) string {
	return fmt.Sprintf("/v1/jwks/%s", poolID)
}
