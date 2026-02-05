package client

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain"
	encryptMocks "github.com/mandacode-lab/mc-idp/internal/port/encrypt/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyClientService_Execute_ValidCredentials(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	testClient := fixture.Client()
	validSecret := "valid-secret"

	cmd := VerifyClientCmd{
		ClientID: testClient.ClientID().String(),
		Secret:   validSecret,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockEncryptor.EXPECT().Decrypt([]byte(testClient.Secret())).Return(domain.NewSecureBytes([]byte(validSecret)), nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Valid)
}

func TestVerifyClientService_Execute_InvalidClientID(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	cmd := VerifyClientCmd{
		ClientID: "",
		Secret:   "some-secret",
	}

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestVerifyClientService_Execute_ClientNotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	testClient := fixture.Client()

	cmd := VerifyClientCmd{
		ClientID: testClient.ClientID().String(),
		Secret:   "some-secret",
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Valid)
}

func TestVerifyClientService_Execute_InvalidSecret(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	testClient := fixture.Client()
	invalidSecret := "wrong-secret"
	storedSecret := "different-secret"

	cmd := VerifyClientCmd{
		ClientID: testClient.ClientID().String(),
		Secret:   invalidSecret,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockEncryptor.EXPECT().Decrypt([]byte(testClient.Secret())).Return(domain.NewSecureBytes([]byte(storedSecret)), nil)

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Valid)
}

func TestVerifyClientService_Execute_FindError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	testClient := fixture.Client()

	cmd := VerifyClientCmd{
		ClientID: testClient.ClientID().String(),
		Secret:   "some-secret",
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestVerifyClientService_Execute_DecryptError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	service := NewVerifyClientService(mockClientRepo, mockEncryptor)

	testClient := fixture.Client()

	cmd := VerifyClientCmd{
		ClientID: testClient.ClientID().String(),
		Secret:   "some-secret",
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockEncryptor.EXPECT().Decrypt([]byte(testClient.Secret())).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
