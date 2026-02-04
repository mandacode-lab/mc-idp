package pool

import (
	"context"
	"testing"

	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeletePoolService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewDeletePoolService(mockRepo)

	testPool := fixture.Pool()
	cmd := DeletePoolCmd{PoolID: testPool.PoolID()}

	mockRepo.EXPECT().Delete(ctx, testPool.PoolID()).Return(nil)

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestDeletePoolService_Execute_RepositoryError(t *testing.T) {
	ctx := context.Background()
	mockRepo := repoMocks.NewPoolRepositoryMock(t)
	service := NewDeletePoolService(mockRepo)

	testPool := fixture.Pool()
	cmd := DeletePoolCmd{PoolID: testPool.PoolID()}

	mockRepo.EXPECT().Delete(ctx, testPool.PoolID()).Return(assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}
