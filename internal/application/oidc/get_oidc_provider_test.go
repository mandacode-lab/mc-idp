package oidc

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOIDCProviderService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewGetOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()

	cmd := GetOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	providerWithOIDC := provider.NewProvider(
		testProvider.ID(),
		testProvider.ProviderID(),
		testProvider.Name(),
		testProvider.Provider(),
		testProvider.Enabled(),
		&testOIDC,
		testProvider.CreatedAt(),
		testProvider.UpdatedAt(),
	)

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(providerWithOIDC, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, testOIDC.IssuerURL(), result.IssuerURL)
	assert.Equal(t, testOIDC.ClientID(), result.ClientID)
	assert.Equal(t, testOIDC.RedirectURI(), result.RedirectURI)
	assert.Equal(t, testOIDC.Scopes(), result.Scopes)
}

func TestGetOIDCProviderService_Execute_NotFound(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewGetOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()

	cmd := GetOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetOIDCProviderService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewGetOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()

	cmd := GetOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetOIDCProviderService_Execute_NoOIDCProvider(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewGetOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()

	cmd := GetOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	providerWithoutOIDC := provider.NewProvider(
		testProvider.ID(),
		testProvider.ProviderID(),
		testProvider.Name(),
		testProvider.Provider(),
		testProvider.Enabled(),
		nil,
		testProvider.CreatedAt(),
		testProvider.UpdatedAt(),
	)

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(providerWithoutOIDC, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
