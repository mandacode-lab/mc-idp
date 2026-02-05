package client

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	encryptMocks "github.com/mandacode-lab/mc-idp/internal/port/encrypt/mocks"
	randMocks "github.com/mandacode-lab/mc-idp/internal/port/rand/mocks"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRotateClientSecretService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	generatedSecret := "new-test-secret-64-characters-long-random-string-here-123456789012345678"
	rawSecret := []byte(generatedSecret)
	encryptedSecret := []byte("new-encrypted-secret-value")

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(encryptedSecret, nil)

	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).RunAndReturn(func(_ context.Context, c *client.Client) error {
		return nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, rawSecret, result.RawSecret)
}

func TestRotateClientSecretService_Execute_NotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestRotateClientSecretService_Execute_FindError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestRotateClientSecretService_Execute_GenerateSecretError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestRotateClientSecretService_Execute_EncryptError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	generatedSecret := "new-test-secret-64-characters-long-random-string-here-123456789012345678"

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestRotateClientSecretService_Execute_UpdateError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewRotateClientSecretService(mockClientRepo, mockEncryptor, mockRand)

	testClient := fixture.Client()
	cmd := RotateClientSecretCmd{ClientID: testClient.ClientID()}

	generatedSecret := "new-test-secret-64-characters-long-random-string-here-123456789012345678"
	encryptedSecret := []byte("new-encrypted-secret-value")

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(testClient, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(encryptedSecret, nil)
	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).Return(assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
