package oidc

import (
	"context"
	"testing"

	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteOIDCProviderService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewDeleteOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()

	cmd := DeleteOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	mockProviderRepo.EXPECT().Delete(ctx, testProvider.ProviderID()).Return(nil)

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestDeleteOIDCProviderService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockProviderRepo := repoMocks.NewProviderRepositoryMock(t)
	service := NewDeleteOIDCProviderService(mockProviderRepo)

	testProvider := fixture.Provider()

	cmd := DeleteOIDCProviderCmd{ProviderID: testProvider.ProviderID()}

	mockProviderRepo.EXPECT().Delete(ctx, testProvider.ProviderID()).Return(assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}
