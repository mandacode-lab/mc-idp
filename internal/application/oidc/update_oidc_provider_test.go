package oidc

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdateOIDCProviderService_UpdateIssuerURL_Success(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")

	cmd := UpdateOIDCProviderCmd{
		ProviderID: testProvider.ProviderID(),
		IssuerURL:  &newIssuerURL,
	}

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
	mockProviderRepo.EXPECT().Update(ctx, mock.AnythingOfType("*provider.Provider")).RunAndReturn(func(_ context.Context, p *provider.Provider) error {
		assert.Equal(t, newIssuerURL, p.OIDC().IssuerURL())
		return nil
	})

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestUpdateOIDCProviderService_UpdateAllFields_Success(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")
	newClientID := provider.ClientID("new-client-id")
	newClientSecret := provider.EncryptedClientSecret("new-encrypted-secret")
	newRedirectURI := provider.RedirectURI("https://new-redirect.example.com/callback")
	newScopes := []provider.Scope{provider.Scope("openid"), provider.Scope("profile")}

	cmd := UpdateOIDCProviderCmd{
		ProviderID:   testProvider.ProviderID(),
		IssuerURL:    &newIssuerURL,
		ClientID:     &newClientID,
		ClientSecret: &newClientSecret,
		RedirectURI:  &newRedirectURI,
		Scopes:       newScopes,
	}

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
	mockProviderRepo.EXPECT().Update(ctx, mock.AnythingOfType("*provider.Provider")).RunAndReturn(func(_ context.Context, p *provider.Provider) error {
		updatedOIDC := p.OIDC()
		assert.Equal(t, newIssuerURL, updatedOIDC.IssuerURL())
		assert.Equal(t, newClientID, updatedOIDC.ClientID())
		assert.Equal(t, newClientSecret, updatedOIDC.ClientSecret())
		assert.Equal(t, newRedirectURI, updatedOIDC.RedirectURI())
		assert.Equal(t, newScopes, updatedOIDC.Scopes())
		return nil
	})

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestUpdateOIDCProviderService_NotFound(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")

	cmd := UpdateOIDCProviderCmd{
		ProviderID: testProvider.ProviderID(),
		IssuerURL:  &newIssuerURL,
	}

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(nil, nil)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestUpdateOIDCProviderService_FindError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")

	cmd := UpdateOIDCProviderCmd{
		ProviderID: testProvider.ProviderID(),
		IssuerURL:  &newIssuerURL,
	}

	mockProviderRepo.EXPECT().FindByProviderID(ctx, testProvider.ProviderID()).Return(nil, assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestUpdateOIDCProviderService_NoOIDCProvider(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")

	cmd := UpdateOIDCProviderCmd{
		ProviderID: testProvider.ProviderID(),
		IssuerURL:  &newIssuerURL,
	}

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

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestUpdateOIDCProviderService_UpdateError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewUpdateOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()
	testOIDC := fixture.OIDCProvider()
	newIssuerURL := provider.IssuerURL("https://new-issuer.example.com")

	cmd := UpdateOIDCProviderCmd{
		ProviderID: testProvider.ProviderID(),
		IssuerURL:  &newIssuerURL,
	}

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
	mockProviderRepo.EXPECT().Update(ctx, mock.AnythingOfType("*provider.Provider")).Return(assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}
