package pool

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	randMocks "github.com/mandacode-lab/mc-idp/internal/port/rand/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreatePoolService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreatePoolService(mockRepo, mockRand)

	testPool := fixture.Pool()
	cmd := CreatePoolCmd{
		Name:        testPool.Name(),
		Description: testPool.Description(),
		Issuer:      testPool.Issuer(),
	}

	generatedPoolID := testPool.PoolID()

	mockRand.EXPECT().GenerateUUID().Return(generatedPoolID.String(), nil)

	var savedPool *pool.Pool
	mockRepo.EXPECT().Create(ctx, mock.AnythingOfType("*pool.Pool")).RunAndReturn(func(_ context.Context, p *pool.Pool) (*pool.Pool, error) {
		assert.Equal(t, generatedPoolID, p.PoolID())
		assert.Equal(t, cmd.Name, p.Name())
		assert.Equal(t, cmd.Description, p.Description())
		assert.Equal(t, cmd.Issuer, p.Issuer())
		assert.NotNil(t, p.CreatedAt())
		assert.NotNil(t, p.UpdatedAt())

		savedPool = fixture.Pool(
			fixture.WithPoolID(p.PoolID()),
			fixture.WithPoolName(p.Name()),
			fixture.WithPoolDescription(p.Description()),
			fixture.WithPoolIssuer(p.Issuer()),
			fixture.WithPoolTimestamps(p.CreatedAt(), p.UpdatedAt()),
		)
		return savedPool, nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, savedPool.PoolID().String(), result.Pool.ID)
	assert.Equal(t, savedPool.Name().String(), result.Pool.Name)
	assert.Equal(t, savedPool.Description().String(), result.Pool.Description)
	assert.Equal(t, savedPool.Issuer().String(), result.Pool.Issuer)
	assert.False(t, savedPool.CreatedAt().IsZero())
	assert.False(t, savedPool.UpdatedAt().IsZero())
}

func TestCreatePoolService_Execute_GenerateUUIDError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreatePoolService(mockRepo, mockRand)

	testPool := fixture.Pool()
	cmd := CreatePoolCmd{
		Name:        testPool.Name(),
		Description: testPool.Description(),
		Issuer:      testPool.Issuer(),
	}

	mockRand.EXPECT().GenerateUUID().Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreatePoolService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreatePoolService(mockRepo, mockRand)

	testPool := fixture.Pool()
	cmd := CreatePoolCmd{
		Name:        testPool.Name(),
		Description: testPool.Description(),
		Issuer:      testPool.Issuer(),
	}

	mockRand.EXPECT().GenerateUUID().Return(testPool.PoolID().String(), nil)
	mockRepo.EXPECT().Create(ctx, mock.AnythingOfType("*pool.Pool")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
