package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	randmock "github.com/mandacode-lab/mc-idp/internal/port/rand/mocks"
	repomock "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
)

func TestNewProviderFromDomain(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-id")
	name, _ := provider.NewProviderName("test-provider")
	now := time.Now()

	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{
		provider.Scope("openid"),
		provider.Scope("profile"),
	}
	provID := provider.ProviderID("test-id")

	oidcProvider := provider.NewOIDCProvider(
		issuerURL,
		clientID,
		clientSecret,
		redirectURI,
		scopes,
		provID,
	)

	p := provider.NewProvider(
		nil,
		providerID,
		name,
		provider.AuthProviderTypeOIDC,
		true,
		&oidcProvider,
		now,
		now,
	)

	view := NewProviderFromDomain(p)

	assert.Equal(t, "test-id", view.ID)
	assert.Equal(t, "test-provider", view.Name)
	assert.Equal(t, "OIDC", view.Type)
	assert.True(t, view.Enabled)
	assert.NotNil(t, view.OIDC)
	assert.Equal(t, "https://accounts.google.com", view.OIDC.IssuerURL)
	assert.Equal(t, "test-client-id", view.OIDC.ClientID)
	assert.Equal(t, "https://example.com/callback", view.OIDC.RedirectURI)
	assert.Equal(t, []string{"openid", "profile"}, view.OIDC.Scopes)
}

func TestNewProviderFromDomain_WithoutOIDC(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-id")
	name, _ := provider.NewProviderName("test-provider")
	now := time.Now()

	p := provider.NewProvider(
		nil,
		providerID,
		name,
		provider.AuthProviderType("SAML"),
		true,
		nil, // No OIDC
		now,
		now,
	)

	view := NewProviderFromDomain(p)

	assert.Equal(t, "test-id", view.ID)
	assert.Equal(t, "test-provider", view.Name)
	assert.Equal(t, "SAML", view.Type)
	assert.True(t, view.Enabled)
	assert.Nil(t, view.OIDC)
}

func TestScopesToStrings(t *testing.T) {
	scopes := []provider.Scope{
		provider.Scope("openid"),
		provider.Scope("profile"),
		provider.Scope("email"),
	}

	result := scopesToStrings(scopes)

	assert.Equal(t, []string{"openid", "profile", "email"}, result)
}

func TestNewProviderSliceFromDomain(t *testing.T) {
	providerID1, _ := provider.NewProviderID("test-id-1")
	name1, _ := provider.NewProviderName("provider-1")
	now := time.Now()

	p1 := provider.NewProvider(
		nil,
		providerID1,
		name1,
		provider.AuthProviderTypeOIDC,
		true,
		nil,
		now,
		now,
	)

	providerID2, _ := provider.NewProviderID("test-id-2")
	name2, _ := provider.NewProviderName("provider-2")

	p2 := provider.NewProvider(
		nil,
		providerID2,
		name2,
		provider.AuthProviderType("SAML"),
		true,
		nil,
		now,
		now,
	)

	providers := []*provider.Provider{p1, p2}
	views := NewProviderSliceFromDomain(providers)

	assert.Len(t, views, 2)
	assert.Equal(t, "test-id-1", views[0].ID)
	assert.Equal(t, "provider-1", views[0].Name)
	assert.Equal(t, "test-id-2", views[1].ID)
	assert.Equal(t, "provider-2", views[1].Name)
}

func TestNewCreateProviderService(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)

	service := NewCreateProviderService(mockRepo, mockRand)

	assert.NotNil(t, service)
}

func TestCreateProviderService_Execute_Success_OIDC(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)
	mockRand.On("GenerateUUID").Return("test-provider-id", nil)

	var createdProvider *provider.Provider
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(func(ctx context.Context, p *provider.Provider) (*provider.Provider, error) {
		createdProvider = p
		return p, nil
	}).Once()

	service := NewCreateProviderService(mockRepo, mockRand)

	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	name, _ := provider.NewProviderName("Google")

	cmd := CreateProviderCmd{
		Name:         name,
		ProviderType: provider.AuthProviderTypeOIDC,
		Enabled:      true,
		OIDC: &CreateOIDCProviderConfig{
			IssuerURL:    issuerURL,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURI:  redirectURI,
			Scopes:       []provider.Scope{provider.Scope("openid"), provider.Scope("profile")},
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "test-provider-id", result.Provider.ID)
	assert.Equal(t, "Google", result.Provider.Name)
	assert.Equal(t, "OIDC", result.Provider.Type)
	assert.True(t, result.Provider.Enabled)
	assert.NotNil(t, result.Provider.OIDC)
	assert.Equal(t, "https://accounts.google.com", result.Provider.OIDC.IssuerURL)
	assert.Equal(t, "test-client-id", result.Provider.OIDC.ClientID)
	assert.NotNil(t, createdProvider)
	mockRand.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestCreateProviderService_Execute_Success_NonOIDC(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)
	mockRand.On("GenerateUUID").Return("test-provider-id", nil)

	var createdProvider *provider.Provider
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(func(ctx context.Context, p *provider.Provider) (*provider.Provider, error) {
		createdProvider = p
		return p, nil
	}).Once()

	service := NewCreateProviderService(mockRepo, mockRand)

	name, _ := provider.NewProviderName("SAML Provider")

	cmd := CreateProviderCmd{
		Name:         name,
		ProviderType: provider.AuthProviderType("SAML"),
		Enabled:      true,
		OIDC:         nil,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "test-provider-id", result.Provider.ID)
	assert.Equal(t, "SAML Provider", result.Provider.Name)
	assert.Equal(t, "SAML", result.Provider.Type)
	assert.Nil(t, result.Provider.OIDC)
	assert.NotNil(t, createdProvider)
	mockRand.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestCreateProviderService_Execute_OIDCConfigWithoutOIDCType(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)

	service := NewCreateProviderService(mockRepo, mockRand)

	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	name, _ := provider.NewProviderName("Google")

	cmd := CreateProviderCmd{
		Name:         name,
		ProviderType: provider.AuthProviderType("SAML"), // Wrong type
		Enabled:      true,
		OIDC: &CreateOIDCProviderConfig{
			IssuerURL:    issuerURL,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURI:  redirectURI,
			Scopes:       []provider.Scope{provider.Scope("openid")},
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrBadRequest))
}

func TestCreateProviderService_Execute_UUIDGenerationError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)
	mockRand.On("GenerateUUID").Return("", errors.New("UUID generation failed"))

	service := NewCreateProviderService(mockRepo, mockRand)

	name, _ := provider.NewProviderName("Test Provider")

	cmd := CreateProviderCmd{
		Name:         name,
		ProviderType: provider.AuthProviderTypeOIDC,
		Enabled:      true,
		OIDC:         nil,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRand.AssertExpectations(t)
}

func TestCreateProviderService_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRand := new(randmock.GeneratorMock)
	mockRand.On("GenerateUUID").Return("test-provider-id", nil)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil, errors.New("database error"))

	service := NewCreateProviderService(mockRepo, mockRand)

	name, _ := provider.NewProviderName("Test Provider")

	cmd := CreateProviderCmd{
		Name:         name,
		ProviderType: provider.AuthProviderTypeOIDC,
		Enabled:      true,
		OIDC:         nil,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRand.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
