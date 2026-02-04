package oidcauth

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/component/auth"
	profileMocks "github.com/mandacode-lab/mc-idp/internal/component/profile/mocks"
	tokenMocks "github.com/mandacode-lab/mc-idp/internal/component/token/mocks"
	userMocks "github.com/mandacode-lab/mc-idp/internal/component/user/mocks"
	encryptMocks "github.com/mandacode-lab/mc-idp/internal/port/encrypt/mocks"
	oidcMocks "github.com/mandacode-lab/mc-idp/internal/port/oidc/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	sessionMocks "github.com/mandacode-lab/mc-idp/internal/port/session/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteOIDCAuthService_Execute_GetAuthSessionError(t *testing.T) {
	ctx := context.Background()
	mockAuthStore := sessionMocks.NewAuthTransactionStoreMock(t)
	mockRefreshTokenStore := sessionMocks.NewRefreshTokenStoreMock(t)
	mockUserRepo := repoMocks.NewUserRepositoryMock(t)
	mockProfileRepo := repoMocks.NewProfileRepositoryMock(t)
	mockPoolProviderRepo := repoMocks.NewPoolProviderRepositoryMock(t)
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockTxManager := repoMocks.NewTxManagerMock(t)
	mockOIDCProvider := oidcMocks.NewOIDCProviderMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockUserCreator := userMocks.NewUserCreatorComponentMock(t)
	mockClaimMapper := profileMocks.NewClaimMapperComponentMock(t)
	mockTokenSetIssuer := tokenMocks.NewTokenSetIssuerComponentMock(t)

	authSessionManager := auth.NewAuthSessionManagerComponent(mockAuthStore, nil)
	service := NewCompleteOIDCAuthService(
		authSessionManager,
		mockUserCreator,
		mockClaimMapper,
		mockTokenSetIssuer,
		mockUserRepo,
		mockProfileRepo,
		mockPoolProviderRepo,
		mockClientRepo,
		mockTxManager,
		mockOIDCProvider,
		mockEncryptor,
		mockRefreshTokenStore,
	)

	testClient := fixture.Client()

	cmd := CompleteOIDCAuthCmd{
		Code:     "test-auth-code",
		State:    "test-state",
		ClientID: testClient.ClientID(),
	}

	mockAuthStore.EXPECT().Get(ctx, cmd.State).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
