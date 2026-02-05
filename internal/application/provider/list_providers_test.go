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

func TestNewListProvidersService(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)

	service := NewListProvidersService(mockRepo)

	assert.NotNil(t, service)
}

func TestListProvidersService_Execute_Success(t *testing.T) {
	providerID1, _ := provider.NewProviderID("test-provider-id-1")
	name1, _ := provider.NewProviderName("Google")

	p1 := provider.NewProvider(
		nil,
		providerID1,
		name1,
		provider.AuthProviderTypeOIDC,
		true,
		nil,
		time.Now(),
		time.Now(),
	)

	providerID2, _ := provider.NewProviderID("test-provider-id-2")
	name2, _ := provider.NewProviderName("SAML Provider")

	p2 := provider.NewProvider(
		nil,
		providerID2,
		name2,
		provider.AuthProviderType("SAML"),
		true,
		nil,
		time.Now(),
		time.Now(),
	)

	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("List", mock.Anything, mock.AnythingOfType("repo.ListOptions"), mock.AnythingOfType("*repo.ProviderRepositoryListFilter")).Return([]*provider.Provider{p1, p2}, nil)

	service := NewListProvidersService(mockRepo)

	cmd := ListProvidersCmd{
		Limit:  10,
		Offset: 0,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Providers, 2)
	assert.Equal(t, "test-provider-id-1", result.Providers[0].ID)
	assert.Equal(t, "Google", result.Providers[0].Name)
	assert.Equal(t, "test-provider-id-2", result.Providers[1].ID)
	assert.Equal(t, "SAML Provider", result.Providers[1].Name)
	mockRepo.AssertExpectations(t)
}

func TestListProvidersService_Execute_WithFilter(t *testing.T) {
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
	mockRepo.On("List", mock.Anything, mock.AnythingOfType("repo.ListOptions"), mock.AnythingOfType("*repo.ProviderRepositoryListFilter")).Return([]*provider.Provider{p}, nil)

	service := NewListProvidersService(mockRepo)

	providerType := provider.AuthProviderTypeOIDC
	nameContains := "Google"
	enabled := true

	cmd := ListProvidersCmd{
		ProviderType: &providerType,
		NameContains: &nameContains,
		Enabled:      &enabled,
		Limit:        10,
		Offset:       0,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Providers, 1)
	mockRepo.AssertExpectations(t)
}

func TestListProvidersService_Execute_EmptyResult(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("List", mock.Anything, mock.AnythingOfType("repo.ListOptions"), mock.AnythingOfType("*repo.ProviderRepositoryListFilter")).Return([]*provider.Provider{}, nil)

	service := NewListProvidersService(mockRepo)

	cmd := ListProvidersCmd{
		Limit:  10,
		Offset: 0,
	}

	result, err := service.Execute(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Providers, 0)
	mockRepo.AssertExpectations(t)
}

func TestListProvidersService_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	mockRepo.On("List", mock.Anything, mock.AnythingOfType("repo.ListOptions"), mock.AnythingOfType("*repo.ProviderRepositoryListFilter")).Return(nil, errors.New("database error"))

	service := NewListProvidersService(mockRepo)

	cmd := ListProvidersCmd{
		Limit:  10,
		Offset: 0,
	}

	result, err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRepo.AssertExpectations(t)
}
