package oidc

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	randMocks "github.com/mandacode-lab/mc-idp/internal/port/rand/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateOIDCProviderService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateOIDCProviderService(mockProviderRepo, mockRand)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()

	cmd := CreateOIDCProviderCmd{
		Name:         testProvider.Name(),
		IssuerURL:    testOIDC.IssuerURL(),
		ClientID:     testOIDC.ClientID(),
		ClientSecret: testOIDC.ClientSecret(),
		RedirectURI:  testOIDC.RedirectURI(),
		Scopes:       testOIDC.Scopes(),
	}

	generatedProviderID := testProvider.ProviderID()

	mockRand.EXPECT().GenerateUUID().Return(generatedProviderID.String(), nil)
	mockProviderRepo.EXPECT().Create(ctx, mock.AnythingOfType("*provider.Provider")).RunAndReturn(func(_ context.Context, p *provider.Provider) (*provider.Provider, error) {
		return p, nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, generatedProviderID.String(), result.Provider.ID)
	assert.Equal(t, testProvider.Name().String(), result.Provider.Name)
}

func TestCreateOIDCProviderService_Execute_GenerateUUIDError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateOIDCProviderService(mockProviderRepo, mockRand)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()

	cmd := CreateOIDCProviderCmd{
		Name:         testProvider.Name(),
		IssuerURL:    testOIDC.IssuerURL(),
		ClientID:     testOIDC.ClientID(),
		ClientSecret: testOIDC.ClientSecret(),
		RedirectURI:  testOIDC.RedirectURI(),
		Scopes:       testOIDC.Scopes(),
	}

	mockRand.EXPECT().GenerateUUID().Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateOIDCProviderService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateOIDCProviderService(mockProviderRepo, mockRand)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()

	cmd := CreateOIDCProviderCmd{
		Name:         testProvider.Name(),
		IssuerURL:    testOIDC.IssuerURL(),
		ClientID:     testOIDC.ClientID(),
		ClientSecret: testOIDC.ClientSecret(),
		RedirectURI:  testOIDC.RedirectURI(),
		Scopes:       testOIDC.Scopes(),
	}

	generatedProviderID := testProvider.ProviderID()

	mockRand.EXPECT().GenerateUUID().Return(generatedProviderID.String(), nil)
	mockProviderRepo.EXPECT().Create(ctx, mock.AnythingOfType("*provider.Provider")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
