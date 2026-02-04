package oidcauth

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/component/auth"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	randMocks "github.com/mandacode-lab/mc-idp/internal/port/rand/mocks"
	sessionMocks "github.com/mandacode-lab/mc-idp/internal/port/session/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestInitOIDCAuthService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockAuthStore := sessionMocks.NewAuthTransactionStoreMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	authSessionManager := auth.NewAuthSessionManagerComponent(mockAuthStore, mockRand)
	service := NewInitOIDCAuthService(authSessionManager)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)
	testProvider := fixture.Provider()

	cmd := InitOIDCAuthCmd{
		ClientID:    testClient.ClientID(),
		PoolID:      testPool.PoolID(),
		ProviderID:  testProvider.ProviderID(),
		RedirectURI: provider.RedirectURI("https://example.com/callback"),
	}

	generatedState := "test-state-32-characters-long"
	generatedNonce := "test-nonce-32-characters-long"

	mockRand.On("GenerateRandomString", mock.AnythingOfType("int")).Return(generatedState, nil).Once()
	mockRand.On("GenerateRandomString", mock.AnythingOfType("int")).Return(generatedNonce, nil).Once()
	mockAuthStore.EXPECT().Save(ctx, mock.AnythingOfType("*session.AuthTransaction")).Return(nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, generatedState, result.State)
	assert.Equal(t, generatedNonce, result.Nonce)
}

func TestInitOIDCAuthService_Execute_GenerateStateError(t *testing.T) {
	ctx := context.Background()
	mockAuthStore := sessionMocks.NewAuthTransactionStoreMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	authSessionManager := auth.NewAuthSessionManagerComponent(mockAuthStore, mockRand)
	service := NewInitOIDCAuthService(authSessionManager)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)
	testProvider := fixture.Provider()

	cmd := InitOIDCAuthCmd{
		ClientID:    testClient.ClientID(),
		PoolID:      testPool.PoolID(),
		ProviderID:  testProvider.ProviderID(),
		RedirectURI: provider.RedirectURI("https://example.com/callback"),
	}

	mockRand.EXPECT().GenerateRandomString(32).Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestInitOIDCAuthService_Execute_SaveError(t *testing.T) {
	ctx := context.Background()
	mockAuthStore := sessionMocks.NewAuthTransactionStoreMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	authSessionManager := auth.NewAuthSessionManagerComponent(mockAuthStore, mockRand)
	service := NewInitOIDCAuthService(authSessionManager)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)
	testProvider := fixture.Provider()

	cmd := InitOIDCAuthCmd{
		ClientID:    testClient.ClientID(),
		PoolID:      testPool.PoolID(),
		ProviderID:  testProvider.ProviderID(),
		RedirectURI: provider.RedirectURI("https://example.com/callback"),
	}

	generatedState := "test-state-32-characters-long"
	generatedNonce := "test-nonce-32-characters-long"

	mockRand.On("GenerateRandomString", mock.AnythingOfType("int")).Return(generatedState, nil).Once()
	mockRand.On("GenerateRandomString", mock.AnythingOfType("int")).Return(generatedNonce, nil).Once()
	mockAuthStore.EXPECT().Save(ctx, mock.AnythingOfType("*session.AuthTransaction")).Return(assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
