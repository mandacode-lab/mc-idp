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
	repomock "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
)

func TestNewGetProviderService(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)

	service := NewGetProviderService(mockRepo)

	assert.NotNil(t, service)
}

func TestGetProviderService_Execute_Success(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid"), provider.Scope("profile")}

	oidcProvider := provider.NewOIDCProvider(
		issuerURL,
		clientID,
		clientSecret,
		redirectURI,
		scopes,
		providerID,
	)

	p := provider.NewProvider(
		nil,
		providerID,
		name,
		provider.AuthProviderTypeOIDC,
		true,
		&oidcProvider,
		time.Now(),
		time.Now(),
	)

	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(p, nil)

	service := NewGetProviderService(mockRepo)

	cmd := GetProviderCmd{
		ProviderID: providerID,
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
	mockRepo.AssertExpectations(t)
}

func TestGetProviderService_Execute_NotFound(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("non-existent-id")
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(nil, nil)

	service := NewGetProviderService(mockRepo)

	cmd := GetProviderCmd{
		ProviderID: providerID,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrNotFound))
	mockRepo.AssertExpectations(t)
}

func TestGetProviderService_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("test-id")
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(nil, errors.New("database error"))

	service := NewGetProviderService(mockRepo)

	cmd := GetProviderCmd{
		ProviderID: providerID,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRepo.AssertExpectations(t)
}

func TestGetProviderService_Execute_NonOIDCProvider(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("SAML Provider")

	p := provider.NewProvider(
		nil,
		providerID,
		name,
		provider.AuthProviderType("SAML"),
		true,
		nil,
		time.Now(),
		time.Now(),
	)

	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(p, nil)

	service := NewGetProviderService(mockRepo)

	cmd := GetProviderCmd{
		ProviderID: providerID,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "test-provider-id", result.Provider.ID)
	assert.Equal(t, "SAML Provider", result.Provider.Name)
	assert.Equal(t, "SAML", result.Provider.Type)
	assert.Nil(t, result.Provider.OIDC)
	mockRepo.AssertExpectations(t)
}
