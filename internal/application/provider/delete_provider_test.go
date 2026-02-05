package provider

import (
	"context"
	"errors"
	"testing"

	"github.com/go-mandacode/merr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	repomock "github.com/mandacode-lab/mc-idp/internal/port/repo/mocks"
)

func TestNewDeleteProviderService(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)

	service := NewDeleteProviderService(mockRepo)

	assert.NotNil(t, service)
}

func TestDeleteProviderService_Execute_Success(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("test-provider-id")
	mockRepo.On("Delete", mock.Anything, providerID).Return(nil)

	service := NewDeleteProviderService(mockRepo)

	cmd := DeleteProviderCmd{
		ProviderID: providerID,
	}

	err := service.Execute(context.Background(), cmd)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteProviderService_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(repomock.ProviderRepositoryMock)
	providerID, _ := provider.NewProviderID("test-provider-id")
	mockRepo.On("Delete", mock.Anything, providerID).Return(errors.New("database error"))

	service := NewDeleteProviderService(mockRepo)

	cmd := DeleteProviderCmd{
		ProviderID: providerID,
	}

	err := service.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.True(t, merr.CheckCode(err, merr.ErrInternal))
	mockRepo.AssertExpectations(t)
}
