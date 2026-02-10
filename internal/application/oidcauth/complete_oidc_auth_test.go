package oidcauth

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/component/auth"
	profileMocks "github.com/mandacode-lab/mc-idp/internal/component/profile/mocks"
	tokenMocks "github.com/mandacode-lab/mc-idp/internal/component/token/mocks"
	userMocks "github.com/mandacode-lab/mc-idp/internal/component/user/mocks"
	cryptoMocks "github.com/mandacode-lab/mc-idp/internal/port/crypto/mocks"
	encoderMocks "github.com/mandacode-lab/mc-idp/internal/port/encoder/mocks"
	encryptMocks "github.com/mandacode-lab/mc-idp/internal/port/encrypt/mocks"
	oidcMocks "github.com/mandacode-lab/mc-idp/internal/port/oidc/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	sessionMocks "github.com/mandacode-lab/mc-idp/internal/port/session/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCompleteOIDCAuthService_Execute_GetAuthSessionError(t *testing.T) {
	ctx := context.Background()
	mockAuthStore := sessionMocks.NewAuthSessionStoreMock(t)
	mockUserSessionStore := sessionMocks.NewUserSessionStoreMock(t)
	mockUserRepo := repoMocks.NewUserRepositoryMock(t)
	mockProfileRepo := repoMocks.NewProfileRepositoryMock(t)
	mockPoolProviderRepo := repoMocks.NewPoolProviderRepositoryMock(t)
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockTxManager := repoMocks.NewTxManagerMock(t)
	mockOIDCProvider := oidcMocks.NewOIDCProviderMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockHasher := cryptoMocks.NewHasherMock(t)
	mockEncoder := encoderMocks.NewEncoderMock(t)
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
		mockUserSessionStore,
		mockHasher,
		mockEncoder,
	)

	testClient := fixture.Client()

	cmd := CompleteOIDCAuthCmd{
		Code:     "test-auth-code",
		State:    "test-state",
		ClientID: testClient.ClientID(),
	}

	// Setup hasher and encoder mocks (won't be called in this test due to early error)
	mockHasher.EXPECT().Hash(mock.Anything).Return([]byte("hashed"), nil).Maybe()
	mockEncoder.EXPECT().EncodeToString(mock.Anything).Return("session-id").Maybe()

	mockAuthStore.EXPECT().Get(ctx, cmd.State).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
