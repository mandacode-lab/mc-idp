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

func TestCreateClientService_Execute_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	generatedClientID := testClient.ClientID().String()
	generatedSecret := "test-secret-64-characters-long-random-string-here-123456789012345678"
	rawSecret := []byte(generatedSecret)
	encryptedSecret := []byte("encrypted-secret-value")

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(testPool, nil)
	mockRand.EXPECT().GenerateRandomString(32).Return(generatedClientID, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(encryptedSecret, nil)

	mockClientRepo.EXPECT().Create(ctx, mock.AnythingOfType("*client.Client")).RunAndReturn(func(_ context.Context, c *client.Client) (*client.Client, error) {
		return c, nil
	})

	result, err := service.Execute(ctx, cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Client)
	assert.Equal(t, generatedClientID, result.Client.ClientID)
	assert.Equal(t, testClient.Name().String(), result.Client.Name)
	assert.Equal(t, testPool.PoolID().String(), result.Client.PoolID)
	assert.Equal(t, rawSecret, result.RawSecret)
}

func TestCreateClientService_Execute_PoolNotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client()

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, nil)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateClientService_Execute_PoolRepositoryError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client()

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateClientService_Execute_GenerateClientIDError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client()

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(testPool, nil)
	mockRand.EXPECT().GenerateRandomString(32).Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateClientService_Execute_GenerateSecretError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client()

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(testPool, nil)
	mockRand.EXPECT().GenerateRandomString(32).Return(testClient.ClientID().String(), nil)
	mockRand.EXPECT().GenerateRandomString(64).Return("", assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateClientService_Execute_EncryptError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client()

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	generatedSecret := "test-secret-64-characters-long-random-string-here-123456789012345678"

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(testPool, nil)
	mockRand.EXPECT().GenerateRandomString(32).Return(testClient.ClientID().String(), nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}

func TestCreateClientService_Execute_ClientRepositoryError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	mockPoolRepo := repoMocks.NewPoolRepositoryMock(t)
	mockEncryptor := encryptMocks.NewEncryptorMock(t)
	mockRand := randMocks.NewGeneratorMock(t)
	service := NewCreateClientService(mockClientRepo, mockPoolRepo, mockEncryptor, mockRand)

	testPool := fixture.Pool()
	testClient := fixture.Client(
		fixture.WithClientPoolID(*testPool.ID()),
	)

	cmd := CreateClientCmd{
		PoolID:    testPool.PoolID(),
		Name:      testClient.Name(),
		Audiences: testClient.Audiences(),
	}

	generatedClientID := testClient.ClientID().String()
	generatedSecret := "test-secret-64-characters-long-random-string-here-123456789012345678"
	encryptedSecret := []byte("encrypted-secret-value")

	mockPoolRepo.EXPECT().FindByPoolID(ctx, testPool.PoolID()).Return(testPool, nil)
	mockRand.EXPECT().GenerateRandomString(32).Return(generatedClientID, nil)
	mockRand.EXPECT().GenerateRandomString(64).Return(generatedSecret, nil)
	mockEncryptor.EXPECT().Encrypt(mock.AnythingOfType("*domain.SecureBytes")).Return(encryptedSecret, nil)
	mockClientRepo.EXPECT().Create(ctx, mock.AnythingOfType("*client.Client")).Return(nil, assert.AnError)

	result, err := service.Execute(ctx, cmd)

	require.Error(t, err)
	require.Nil(t, result)
}
