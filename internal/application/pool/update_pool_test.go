package pool

import (
	"context"
	"testing"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdatePoolService_UpdateName_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewUpdatePoolService(mockRepo)

	existingPool := fixture.Pool()
	newName := pool.PoolName("updated-pool")

	cmd := UpdatePoolCmd{
		PoolID: existingPool.PoolID(),
		Name:   &newName,
	}

	originalCreatedAt := existingPool.CreatedAt()
	originalUpdatedAt := existingPool.UpdatedAt()

	mockRepo.EXPECT().FindByPoolID(ctx, existingPool.PoolID()).Return(existingPool, nil)

	mockRepo.EXPECT().Update(ctx, mock.AnythingOfType("*pool.Pool")).RunAndReturn(func(_ context.Context, p *pool.Pool) error {
		assert.Equal(t, newName, p.Name())
		assert.Equal(t, existingPool.Description(), p.Description())
		assert.Equal(t, existingPool.Issuer(), p.Issuer())
		assert.Equal(t, originalCreatedAt, p.CreatedAt())
		assert.True(t, p.UpdatedAt().After(originalUpdatedAt))
		return nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, newName, result.Pool.Name())
	assert.True(t, result.Pool.UpdatedAt().After(result.Pool.CreatedAt()))
}

func TestUpdatePoolService_UpdateAllFields_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewUpdatePoolService(mockRepo)

	existingPool := fixture.Pool()
	newName := pool.PoolName("updated-pool")
	newDesc := pool.PoolDescription("Updated description")
	newIssuer := pool.Issuer("https://updated.issuer.com")

	cmd := UpdatePoolCmd{
		PoolID:      existingPool.PoolID(),
		Name:        &newName,
		Description: &newDesc,
		Issuer:      &newIssuer,
	}

	originalCreatedAt := existingPool.CreatedAt()
	originalUpdatedAt := existingPool.UpdatedAt()

	mockRepo.EXPECT().FindByPoolID(ctx, existingPool.PoolID()).Return(existingPool, nil)

	mockRepo.EXPECT().Update(ctx, mock.AnythingOfType("*pool.Pool")).RunAndReturn(func(_ context.Context, p *pool.Pool) error {
		assert.Equal(t, newName, p.Name())
		assert.Equal(t, newDesc, p.Description())
		assert.Equal(t, newIssuer, p.Issuer())
		assert.Equal(t, originalCreatedAt, p.CreatedAt())
		assert.True(t, p.UpdatedAt().After(originalUpdatedAt))
		return nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, newName, result.Pool.Name())
	assert.Equal(t, newDesc, result.Pool.Description())
	assert.Equal(t, newIssuer, result.Pool.Issuer())
	assert.True(t, result.Pool.UpdatedAt().After(result.Pool.CreatedAt()))
}

func TestUpdatePoolService_NotFound(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewUpdatePoolService(mockRepo)

	testPool := fixture.Pool()
	newName := pool.PoolName("updated-pool")

	cmd := UpdatePoolCmd{
		PoolID: testPool.PoolID(),
		Name:   &newName,
	}

	mockRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestUpdatePoolService_FindError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewUpdatePoolService(mockRepo)

	testPool := fixture.Pool()
	newName := pool.PoolName("updated-pool")

	cmd := UpdatePoolCmd{
		PoolID: testPool.PoolID(),
		Name:   &newName,
	}

	mockRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestUpdatePoolService_UpdateError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewUpdatePoolService(mockRepo)

	existingPool := fixture.Pool(
		fixture.WithPoolTimestamps(
			time.Now().Add(-24*time.Hour),
			time.Now().Add(-24*time.Hour),
		),
	)
	newName := pool.PoolName("updated-pool")

	cmd := UpdatePoolCmd{
		PoolID: existingPool.PoolID(),
		Name:   &newName,
	}

	mockRepo.EXPECT().FindByPoolID(ctx, existingPool.PoolID()).Return(existingPool, nil)
	mockRepo.EXPECT().Update(ctx, mock.AnythingOfType("*pool.Pool")).Return(assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
