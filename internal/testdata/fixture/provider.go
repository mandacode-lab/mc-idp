package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

var (
	DefaultTestProviderInternalID provider.ProviderInternalID
	DefaultTestProviderID        provider.ProviderID
	DefaultTestProviderName      provider.ProviderName
	DefaultTestProviderType      provider.AuthProviderType
	DefaultTestOIDCProvider      provider.OIDCProvider
)

func init() {
	var err error
	DefaultTestProviderInternalID, err = provider.NewProviderInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestProviderID, err = provider.NewProviderID("test-provider-id-123")
	if err != nil {
		panic(err)
	}
	DefaultTestProviderName, err = provider.NewProviderName("test-provider")
	if err != nil {
		panic(err)
	}
	DefaultTestProviderType, err = provider.NewAuthProviderType("OIDC")
	if err != nil {
		panic(err)
	}
	DefaultTestOIDCProvider = OIDCProvider()
}

type ProviderOption func(*providerBuilder)

type providerBuilder struct {
	id        *provider.ProviderInternalID
	providerID provider.ProviderID
	name      provider.ProviderName
	ptype     provider.AuthProviderType
	enabled   bool
	oidc      provider.OIDCProvider
	createdAt time.Time
	updatedAt time.Time
}

func Provider(opts ...ProviderOption) *provider.Provider {
	builder := &providerBuilder{
		id:        &DefaultTestProviderInternalID,
		providerID: DefaultTestProviderID,
		name:      DefaultTestProviderName,
		ptype:     DefaultTestProviderType,
		enabled:   true,
		oidc:      DefaultTestOIDCProvider,
		createdAt: fixedTime,
		updatedAt: fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	var oidcPtr *provider.OIDCProvider
	if builder.ptype == provider.AuthProviderTypeOIDC {
		oidcPtr = &builder.oidc
	}

	return provider.NewProvider(
		builder.id,
		builder.providerID,
		builder.name,
		builder.ptype,
		builder.enabled,
		oidcPtr,
		builder.createdAt,
		builder.updatedAt,
	)
}

// Provider Options

func WithProviderInternalID(id provider.ProviderInternalID) ProviderOption {
	return func(b *providerBuilder) {
		b.id = &id
	}
}

func WithNoProviderInternalID() ProviderOption {
	return func(b *providerBuilder) {
		b.id = nil
	}
}

func WithProviderID(providerID provider.ProviderID) ProviderOption {
	return func(b *providerBuilder) {
		b.providerID = providerID
	}
}

func WithProviderName(name provider.ProviderName) ProviderOption {
	return func(b *providerBuilder) {
		b.name = name
	}
}

func WithProviderType(ptype provider.AuthProviderType) ProviderOption {
	return func(b *providerBuilder) {
		b.ptype = ptype
	}
}

func WithProviderEnabled(enabled bool) ProviderOption {
	return func(b *providerBuilder) {
		b.enabled = enabled
	}
}

func WithProviderOIDC(oidc provider.OIDCProvider) ProviderOption {
	return func(b *providerBuilder) {
		b.oidc = oidc
	}
}

func WithNoProviderOIDC() ProviderOption {
	return func(b *providerBuilder) {
		// Create empty OIDC provider for non-OIDC types
		b.oidc = provider.OIDCProvider{}
	}
}

func WithProviderCreatedAt(createdAt time.Time) ProviderOption {
	return func(b *providerBuilder) {
		b.createdAt = createdAt
	}
}

func WithProviderUpdatedAt(updatedAt time.Time) ProviderOption {
	return func(b *providerBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithProviderTimestamps(createdAt, updatedAt time.Time) ProviderOption {
	return func(b *providerBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}

// OIDCProvider creates a default test OIDC provider configuration
func OIDCProvider(opts ...OIDCProviderOption) provider.OIDCProvider {
	issuerURL, _ := provider.NewIssuerURL("https://oidc.issuer.com")
	clientID, _ := provider.NewClientID("oidc-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-client-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://test.app.com/callback")
	scope1, _ := provider.NewScope("openid")
	scope2, _ := provider.NewScope("profile")
	scope3, _ := provider.NewScope("email")

	builder := &oidcProviderBuilder{
		issuerURL:    issuerURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []provider.Scope{scope1, scope2, scope3},
		providerID:   DefaultTestProviderID,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return provider.NewOIDCProvider(
		builder.issuerURL,
		builder.clientID,
		builder.clientSecret,
		builder.redirectURI,
		builder.scopes,
		builder.providerID,
	)
}

type OIDCProviderOption func(*oidcProviderBuilder)

type oidcProviderBuilder struct {
	issuerURL    provider.IssuerURL
	clientID     provider.ClientID
	clientSecret provider.EncryptedClientSecret
	redirectURI  provider.RedirectURI
	scopes       []provider.Scope
	providerID   provider.ProviderID
}

func WithOIDCIssuerURL(issuerURL provider.IssuerURL) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.issuerURL = issuerURL
	}
}

func WithOIDCClientID(clientID provider.ClientID) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.clientID = clientID
	}
}

func WithOIDCClientSecret(secret provider.EncryptedClientSecret) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.clientSecret = secret
	}
}

func WithOIDCRedirectURI(redirectURI provider.RedirectURI) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.redirectURI = redirectURI
	}
}

func WithOIDCScopes(scopes []provider.Scope) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.scopes = scopes
	}
}

func WithOIDCProviderID(providerID provider.ProviderID) OIDCProviderOption {
	return func(b *oidcProviderBuilder) {
		b.providerID = providerID
	}
}
