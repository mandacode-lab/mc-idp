package pool

import (
	"context"
	"testing"

	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPoolService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewGetPoolService(mockRepo)

	repositoryPool := fixture.Pool()
	cmd := GetPoolCmd{PoolID: repositoryPool.PoolID()}

	mockRepo.EXPECT().FindByPoolID(ctx, repositoryPool.PoolID()).Return(repositoryPool, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, repositoryPool.PoolID().String(), result.Pool.ID)
	assert.Equal(t, repositoryPool.Name().String(), result.Pool.Name)
	assert.Equal(t, repositoryPool.Description().String(), result.Pool.Description)
	assert.Equal(t, repositoryPool.Issuer().String(), result.Pool.Issuer)
	assert.Equal(t, repositoryPool.CreatedAt(), result.Pool.CreatedAt)
	assert.Equal(t, repositoryPool.UpdatedAt(), result.Pool.UpdatedAt)
}

func TestGetPoolService_Execute_NotFound(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewGetPoolService(mockRepo)

	testPool := fixture.Pool()
	cmd := GetPoolCmd{PoolID: testPool.PoolID()}

	mockRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetPoolService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewGetPoolService(mockRepo)

	testPool := fixture.Pool()
	cmd := GetPoolCmd{PoolID: testPool.PoolID()}

	mockRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
