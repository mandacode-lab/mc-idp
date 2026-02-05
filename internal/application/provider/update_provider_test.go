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

func TestNewUpdateProviderService(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)

	service := NewUpdateProviderService(mockRepo)

	assert.NotNil(t, service)
}

func TestUpdateProviderService_Execute_UpdateName(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	oldName, _ := provider.NewProviderName("Old Name")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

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
		oldName,
		provider.AuthProviderTypeOIDC,
		true,
		&oidcProvider,
		time.Now(),
		time.Now(),
	)

	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(p, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil)

	service := NewUpdateProviderService(mockRepo)

	newName, _ := provider.NewProviderName("New Name")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		Name:       &newName,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "New Name", result.Provider.Name)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_UpdateEnabled(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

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
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil)

	service := NewUpdateProviderService(mockRepo)

	disabled := false

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		Enabled:    &disabled,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Provider.Enabled)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_UpdateIssuerURL(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	oldIssuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

	oidcProvider := provider.NewOIDCProvider(
		oldIssuerURL,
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
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil)

	service := NewUpdateProviderService(mockRepo)

	newIssuerURL, _ := provider.NewIssuerURL("https://new-issuer.com")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			IssuerURL: &newIssuerURL,
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "https://new-issuer.com", result.Provider.OIDC.IssuerURL)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_UpdateRedirectURI(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	oldRedirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

	oidcProvider := provider.NewOIDCProvider(
		issuerURL,
		clientID,
		clientSecret,
		oldRedirectURI,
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
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil)

	service := NewUpdateProviderService(mockRepo)

	newRedirectURI, _ := provider.NewRedirectURI("https://new-callback.com/callback")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			RedirectURI: &newRedirectURI,
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "https://new-callback.com/callback", result.Provider.OIDC.RedirectURI)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_RotateClientSecret(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	oldClientSecret, _ := provider.NewEncryptedClientSecret([]byte("old-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

	oidcProvider := provider.NewOIDCProvider(
		issuerURL,
		clientID,
		oldClientSecret,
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
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(nil)

	service := NewUpdateProviderService(mockRepo)

	newClientSecret, _ := provider.NewEncryptedClientSecret([]byte("new-secret"))

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			ClientSecret: &newClientSecret,
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_NotFound(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("non-existent-id")
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(nil, nil)

	service := NewUpdateProviderService(mockRepo)

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrNotFound))
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_RepositoryFindError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("test-id")
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(nil, errors.New("database error"))

	service := NewUpdateProviderService(mockRepo)

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_RepositoryUpdateError(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")

	p := provider.NewProvider(
		nil,
		providerID,
		name,
		provider.AuthProviderTypeOIDC,
		true,
		nil,
		time.Now(),
		time.Now(),
	)

	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("FindByProviderID", mock.Anything, providerID).Return(p, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*provider.Provider")).Return(errors.New("database error"))

	service := NewUpdateProviderService(mockRepo)

	newName, _ := provider.NewProviderName("New Name")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		Name:       &newName,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_OIDCConfigOnNonOIDCProvider(t *testing.T) {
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

	service := NewUpdateProviderService(mockRepo)

	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			IssuerURL: &issuerURL,
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrBadRequest))
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_UpdateClientIDNotSupported(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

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

	service := NewUpdateProviderService(mockRepo)

	newClientID, _ := provider.NewClientID("new-client-id")

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			ClientID: &newClientID,
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrBadRequest))
	mockRepo.AssertExpectations(t)
}

func TestUpdateProviderService_Execute_UpdateScopesNotSupported(t *testing.T) {
	providerID, _ := provider.NewProviderID("test-provider-id")
	name, _ := provider.NewProviderName("Google")
	issuerURL, _ := provider.NewIssuerURL("https://accounts.google.com")
	clientID, _ := provider.NewClientID("test-client-id")
	clientSecret, _ := provider.NewEncryptedClientSecret([]byte("encrypted-secret"))
	redirectURI, _ := provider.NewRedirectURI("https://example.com/callback")
	scopes := []provider.Scope{provider.Scope("openid")}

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

	service := NewUpdateProviderService(mockRepo)

	cmd := UpdateProviderCmd{
		ProviderID: providerID,
		OIDC: &UpdateOIDCProviderConfig{
			Scopes: []provider.Scope{provider.Scope("openid"), provider.Scope("profile")},
		},
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrBadRequest))
	mockRepo.AssertExpectations(t)
}
