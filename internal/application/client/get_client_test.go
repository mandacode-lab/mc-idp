package client

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetClientService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewGetClientService(mockClientRepo)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)
	cmd := GetClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindFullByClientID(ctx, testClient.ClientID()).Return(&repo.FullClient{
		Client: testClient,
		Pool:   testPool,
	}, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, testClient.ClientID().String(), result.Client.ClientID)
	assert.Equal(t, testClient.Name().String(), result.Client.Name)
	assert.Equal(t, testPool.PoolID().String(), result.Client.PoolID)
}

func TestGetClientService_Execute_NotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewGetClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := GetClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindFullByClientID(ctx, testClient.ClientID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetClientService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewGetClientService(mockClientRepo)

	testClient := fixture.Client()
	cmd := GetClientCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindFullByClientID(ctx, testClient.ClientID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
