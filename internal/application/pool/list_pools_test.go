package pool

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPoolsService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListPoolsService(mockRepo)

	nameFilter := "test"
	cmd := ListPoolsCmd{
		NameContains: &nameFilter,
		Limit:        10,
		Offset:       0,
	}

	repositoryPools := []*pool.Pool{
		fixture.Pool(
			fixture.WithPoolID(fixture.DefaultTestPoolID),
			fixture.WithPoolName(pool.PoolName("test-pool-1")),
		),
		fixture.Pool(
			fixture.WithPoolID(pool.PoolID("pool-2")),
			fixture.WithPoolName(pool.PoolName("test-pool-2")),
		),
	}

	mockRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.PoolRepositoryListFilter{
		NameContains: cmd.NameContains,
	}).Return(repositoryPools, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, result.Pools, 2)

	assert.Equal(t, repositoryPools[0].PoolID().String(), result.Pools[0].ID)
	assert.Equal(t, repositoryPools[0].Name().String(), result.Pools[0].Name)
	assert.Equal(t, repositoryPools[1].PoolID().String(), result.Pools[1].ID)
	assert.Equal(t, repositoryPools[1].Name().String(), result.Pools[1].Name)
}

func TestListPoolsService_Execute_EmptyResult(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListPoolsService(mockRepo)

	cmd := ListPoolsCmd{
		Limit:  10,
		Offset: 0,
	}

	mockRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.PoolRepositoryListFilter{
		NameContains: cmd.NameContains,
	}).Return([]*pool.Pool{}, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Empty(t, result.Pools)
}

func TestListPoolsService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewListPoolsService(mockRepo)

	cmd := ListPoolsCmd{
		Limit:  10,
		Offset: 0,
	}

	mockRepo.EXPECT().List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.PoolRepositoryListFilter{
		NameContains: cmd.NameContains,
	}).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
