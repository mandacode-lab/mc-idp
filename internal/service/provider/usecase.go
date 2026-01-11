package provider

import "context"

type UseCase interface {
	CreateProvider(ctx context.Context, input CreateProviderInput) (*CreateProviderResult, error)
	GetProvider(ctx context.Context, input GetProviderInput) (*GetProviderResult, error)
	UpdateProvider(ctx context.Context, input UpdateProviderInput) (*UpdateProviderResult, error)
	DeleteProvider(ctx context.Context, input DeleteProviderInput) (*DeleteProviderResult, error)
	ListProviders(ctx context.Context, input ListProvidersInput) (*ListProvidersResult, error)
	EnableProvider(ctx context.Context, input EnableProviderInput) (*EnableProviderResult, error)
	DisableProvider(ctx context.Context, input DisableProviderInput) (*DisableProviderResult, error)
	SetAttributeMapping(ctx context.Context, input SetAttributeMappingInput) (*SetAttributeMappingResult, error)
	GetAttributeMappings(ctx context.Context, input GetAttributeMappingsInput) (*GetAttributeMappingsResult, error)
	RemoveAttributeMapping(ctx context.Context, input RemoveAttributeMappingInput) (*RemoveAttributeMappingResult, error)
}
