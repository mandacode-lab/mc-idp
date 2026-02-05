package client

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestListClientsService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListClientsService(mockClientRepo, mockPoolRepo)

	testPool := fixture.Pool()
	poolID := testPool.PoolID()
	nameFilter := "test"
	cmd := ListClientsCmd{
		PoolID:       &poolID,
		NameContains: &nameFilter,
		Limit:        10,
		Offset:       0,
	}

	repositoryClients := []*client.Client{
		fixture.Client(
			fixture.WithClientPoolID(*testPool.ID()),
			fixture.WithClientID(client.ClientID("client-1")),
			fixture.WithClientName(client.ClientName("test-client-1")),
		),
		fixture.Client(
			fixture.WithClientPoolID(*testPool.ID()),
			fixture.WithClientID(client.ClientID("client-2")),
			fixture.WithClientName(client.ClientName("test-client-2")),
		),
	}

	mockClientRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       cmd.PoolID,
		NameContains: cmd.NameContains,
	}).Return(repositoryClients, nil)

	mockPoolRepo.EXPECT().FindByID(ctx, mock.Anything).Return(testPool, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, result.Clients, 2)
	assert.Equal(t, 2, result.Total)
	assert.Equal(t, repositoryClients[0].ClientID().String(), result.Clients[0].ClientID)
	assert.Equal(t, repositoryClients[1].ClientID().String(), result.Clients[1].ClientID)
}

func TestListClientsService_Execute_EmptyResult(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListClientsService(mockClientRepo, mockPoolRepo)

	cmd := ListClientsCmd{
		Limit:  10,
		Offset: 0,
	}

	mockClientRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       cmd.PoolID,
		NameContains: cmd.NameContains,
	}).Return([]*client.Client{}, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Empty(t, result.Clients)
	assert.Equal(t, 0, result.Total)
}

func TestListClientsService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListClientsService(mockClientRepo, mockPoolRepo)

	cmd := ListClientsCmd{
		Limit:  10,
		Offset: 0,
	}

	mockClientRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       cmd.PoolID,
		NameContains: cmd.NameContains,
	}).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestListClientsService_Execute_PoolNotFoundError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListClientsService(mockClientRepo, mockPoolRepo)

	testPool := fixture.Pool()
	poolID := testPool.PoolID()
	cmd := ListClientsCmd{
		PoolID: &poolID,
		Limit:  10,
		Offset: 0,
	}

	repositoryClients := []*client.Client{
		fixture.Client(
			fixture.WithClientPoolID(*testPool.ID()),
		),
	}

	mockClientRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ClientRepositoryListFilter{
		PoolID:       cmd.PoolID,
		NameContains: cmd.NameContains,
	}).Return(repositoryClients, nil)

	mockPoolRepo.EXPECT().FindByID(ctx, mock.Anything).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
