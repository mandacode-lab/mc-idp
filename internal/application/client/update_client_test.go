package client

import (
	"context"
	"testing"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	repoMocks "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
	"github.com/mandacode-lab/mc-idp/internal/testdata/fixture"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdateClientService_UpdateName_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	existingClient := fixture.Client()
	newName := client.ClientName("updated-client")

	cmd := UpdateClientCmd{
		ID:   existingClient.ClientID(),
		Name: &newName,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, existingClient.ClientID()).Return(existingClient, nil)

	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).RunAndReturn(func(_ context.Context, c *client.Client) error {
		assert.Equal(t, newName, c.Name())
		return nil
	})

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestUpdateClientService_UpdateAudiences_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	existingClient := fixture.Client()
	newAudiences := []client.Audience{
		client.Audience("https://new-audience-1.com"),
		client.Audience("https://new-audience-2.com"),
	}

	cmd := UpdateClientCmd{
		ID:        existingClient.ClientID(),
		Audiences: &newAudiences,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, existingClient.ClientID()).Return(existingClient, nil)

	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).RunAndReturn(func(_ context.Context, c *client.Client) error {
		assert.Equal(t, newAudiences, c.Audiences())
		return nil
	})

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestUpdateClientService_UpdateAllFields_Success(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	existingClient := fixture.Client()
	newName := client.ClientName("updated-client")
	newAudiences := []client.Audience{
		client.Audience("https://new-audience-1.com"),
		client.Audience("https://new-audience-2.com"),
	}

	cmd := UpdateClientCmd{
		ID:        existingClient.ClientID(),
		Name:      &newName,
		Audiences: &newAudiences,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, existingClient.ClientID()).Return(existingClient, nil)

	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).RunAndReturn(func(_ context.Context, c *client.Client) error {
		assert.Equal(t, newName, c.Name())
		assert.Equal(t, newAudiences, c.Audiences())
		return nil
	})

	err := service.Execute(ctx, cmd)

	require.NoError(t, err)
}

func TestUpdateClientService_NotFound(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	testClient := fixture.Client()
	newName := client.ClientName("updated-client")

	cmd := UpdateClientCmd{
		ID:   testClient.ClientID(),
		Name: &newName,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, nil)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestUpdateClientService_FindError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	testClient := fixture.Client()
	newName := client.ClientName("updated-client")

	cmd := UpdateClientCmd{
		ID:   testClient.ClientID(),
		Name: &newName,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, testClient.ClientID()).Return(nil, assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}

func TestUpdateClientService_UpdateError(t *testing.T) {
	ctx := context.Background()
	mockClientRepo := repoMocks.NewClientRepositoryMock(t)
	service := NewUpdateClientService(mockClientRepo)

	existingClient := fixture.Client()
	newName := client.ClientName("updated-client")

	cmd := UpdateClientCmd{
		ID:   existingClient.ClientID(),
		Name: &newName,
	}

	mockClientRepo.EXPECT().FindByClientID(ctx, existingClient.ClientID()).Return(existingClient, nil)
	mockClientRepo.EXPECT().Update(ctx, mock.AnythingOfType("*client.Client")).Return(assert.AnError)

	err := service.Execute(ctx, cmd)

	require.Error(t, err)
}
