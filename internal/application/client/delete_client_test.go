package client

import (
	"context"
	"testing"

	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteClientService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewDeleteClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := DeleteClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockClientRepo.EXPECT().Delete(ctx, testClient.ClientID()).Return(nil)

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestDeleteClientService_Execute_NotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewDeleteClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := DeleteClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, nil)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestDeleteClientService_Execute_FindError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewDeleteClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := DeleteClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestDeleteClientService_Execute_DeleteError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewDeleteClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := DeleteClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockClientRepo.EXPECT().Delete(ctx, testClient.ClientID()).Return(assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}
