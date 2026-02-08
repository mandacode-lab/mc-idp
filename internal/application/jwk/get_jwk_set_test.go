package jwk

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	jwkport "github.com/mandacode-lab/mc-idp/internal/port/jwk"
	jwkMocks "github.com/mandacode-lab/mc-idp/internal/port/jwk/mocks"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetJWKSetService_Execute_CacheHit(t *testing.T) {
	ctx := context.Background()
	mockTokenPolicyRepo := repoMocks.NewTokenPolicyRepositoryMock(t)
	mockJWKBuilder := jwkMocks.NewJWKBuilderMock(t)
	mockJWKSetStore := jwkMocks.NewJWKCacheStoreMock(t)
	service := NewGetJWKSetService(mockTokenPolicyRepo, mockJWKBuilder, mockJWKSetStore)

	testPool := fixture.Pool()
	testSigningKey := fixture.SigningKey()
	cachedJWKSet := &jwkport.JWKSet{
		PoolID: testPool.PoolID(),
		Keys:   []jwkport.JWK{{Kid: testSigningKey.KID()}},
	}

	cmd := GetJWKSetCmd{PoolID: testPool.PoolID()}

	mockJWKSetStore.EXPECT().GetByPoolID(ctx, testPool.PoolID()).Return(cachedJWKSet, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, cachedJWKSet.Keys, result.Keys)
}

func TestGetJWKSetService_Execute_CacheMiss_Success(t *testing.T) {
	ctx := context.Background()
	mockTokenPolicyRepo := repoMocks.NewTokenPolicyRepositoryMock(t)
	mockJWKBuilder := jwkMocks.NewJWKBuilderMock(t)
	mockJWKSetStore := jwkMocks.NewJWKCacheStoreMock(t)
	service := NewGetJWKSetService(mockTokenPolicyRepo, mockJWKBuilder, mockJWKSetStore)

	testPool := fixture.Pool()
	testSigningKey := fixture.SigningKey()
	testTokenPolicy := fixture.TokenPolicy(
		fixture.WithTokenPolicyPoolID(*testPool.ID()),
		fixture.WithCurrentKeyID(testSigningKey.KID()),
	)

	builtJWK := jwkport.JWK{Kid: testSigningKey.KID()}

	cmd := GetJWKSetCmd{PoolID: testPool.PoolID()}

	mockJWKSetStore.EXPECT().GetByPoolID(ctx, testPool.PoolID()).Return(nil, nil)
	mockTokenPolicyRepo.EXPECT().FindFullByPoolID(ctx, testPool.PoolID()).Return(map[tokenpolicy.TokenType]*repo.FullTokenPolicy{
		testTokenPolicy.TokenType(): {
			TokenPolicy:       testTokenPolicy,
			CurrentSigningKey: testSigningKey,
		},
	}, nil)
	mockJWKBuilder.EXPECT().BuildSet(mock.AnythingOfType("[]*signingkey.SigningKey")).Return([]jwkport.JWK{builtJWK}, nil)
	mockJWKSetStore.EXPECT().Save(ctx, mock.Anything).Return(nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, result.Keys, 1)
	assert.Equal(t, builtJWK.Kid, result.Keys[0].Kid)
}

func TestGetJWKSetService_Execute_CacheStoreError(t *testing.T) {
	ctx := context.Background()
	mockTokenPolicyRepo := repoMocks.NewTokenPolicyRepositoryMock(t)
	mockJWKBuilder := jwkMocks.NewJWKBuilderMock(t)
	mockJWKSetStore := jwkMocks.NewJWKCacheStoreMock(t)
	service := NewGetJWKSetService(mockTokenPolicyRepo, mockJWKBuilder, mockJWKSetStore)

	testPool := fixture.Pool()

	cmd := GetJWKSetCmd{PoolID: testPool.PoolID()}

	mockJWKSetStore.EXPECT().GetByPoolID(ctx, testPool.PoolID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetJWKSetService_Execute_FindTokenPoliciesError(t *testing.T) {
	ctx := context.Background()
	mockTokenPolicyRepo := repoMocks.NewTokenPolicyRepositoryMock(t)
	mockJWKBuilder := jwkMocks.NewJWKBuilderMock(t)
	mockJWKSetStore := jwkMocks.NewJWKCacheStoreMock(t)
	service := NewGetJWKSetService(mockTokenPolicyRepo, mockJWKBuilder, mockJWKSetStore)

	testPool := fixture.Pool()

	cmd := GetJWKSetCmd{PoolID: testPool.PoolID()}

	mockJWKSetStore.EXPECT().GetByPoolID(ctx, testPool.PoolID()).Return(nil, nil)
	mockTokenPolicyRepo.EXPECT().FindFullByPoolID(ctx, testPool.PoolID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestGetJWKSetService_Execute_BuildJWKSetError(t *testing.T) {
	ctx := context.Background()
	mockTokenPolicyRepo := repoMocks.NewTokenPolicyRepositoryMock(t)
	mockJWKBuilder := jwkMocks.NewJWKBuilderMock(t)
	mockJWKSetStore := jwkMocks.NewJWKCacheStoreMock(t)
	service := NewGetJWKSetService(mockTokenPolicyRepo, mockJWKBuilder, mockJWKSetStore)

	testPool := fixture.Pool()
	testSigningKey := fixture.SigningKey()
	testTokenPolicy := fixture.TokenPolicy(
		fixture.WithTokenPolicyPoolID(*testPool.ID()),
		fixture.WithCurrentKeyID(testSigningKey.KID()),
	)

	cmd := GetJWKSetCmd{PoolID: testPool.PoolID()}

	mockJWKSetStore.EXPECT().GetByPoolID(ctx, testPool.PoolID()).Return(nil, nil)
	mockTokenPolicyRepo.EXPECT().FindFullByPoolID(ctx, testPool.PoolID()).Return(map[tokenpolicy.TokenType]*repo.FullTokenPolicy{
		testTokenPolicy.TokenType(): {
			TokenPolicy:       testTokenPolicy,
			CurrentSigningKey: testSigningKey,
		},
	}, nil)
	mockJWKBuilder.EXPECT().BuildSet(mock.AnythingOfType("[]*signingkey.SigningKey")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
