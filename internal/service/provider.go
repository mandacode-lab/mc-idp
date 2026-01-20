package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type CreateProviderCmd struct {
	Name         provider.ProviderName
	ProviderType provider.AuthProviderType
	Enabled      bool
}

type CreateProviderResult struct {
	ProviderID provider.ProviderID
}

type GetProviderCmd struct {
	ProviderID provider.ProviderID
}

type GetProviderResult struct {
	Provider *provider.Provider
}

type UpdateProviderCmd struct {
	ProviderID   provider.ProviderID
	Name         *provider.ProviderName
	ProviderType *provider.AuthProviderType
	Enabled      *bool
}

type UpdateProviderResult struct {
	Provider *provider.Provider
}

type DeleteProviderCmd struct {
	ProviderID provider.ProviderID
}

type DeleteProviderResult struct {
	Success bool
}

type ListProvidersCmd struct{}

type ListProvidersResult struct {
	Providers []*provider.Provider
}

type EnableProviderCmd struct {
	ProviderID provider.ProviderID
}

type EnableProviderResult struct {
	Provider *provider.Provider
}

type DisableProviderCmd struct {
	ProviderID provider.ProviderID
}

type DisableProviderResult struct {
	Provider *provider.Provider
}

type SetAttributeMappingCmd struct {
	ProviderID       provider.ProviderID
	AttributeID      attr.AttributeID
	ProviderAttrName string
}

type SetAttributeMappingResult struct {
	Success bool
}

type GetAttributeMappingsCmd struct {
	ProviderID provider.ProviderID
}

type GetAttributeMappingsResult struct {
	AttributeMappings []*provider.ProviderAttributeMapping
}

type RemoveAttributeMappingCmd struct {
	ProviderID  provider.ProviderID
	AttributeID attr.AttributeID
}

type RemoveAttributeMappingResult struct {
	Success bool
}

type ProviderService interface {
	CreateProvider(ctx context.Context, input CreateProviderCmd) (*CreateProviderResult, error)
	GetProvider(ctx context.Context, input GetProviderCmd) (*GetProviderResult, error)
	UpdateProvider(ctx context.Context, input UpdateProviderCmd) (*UpdateProviderResult, error)
	DeleteProvider(ctx context.Context, input DeleteProviderCmd) (*DeleteProviderResult, error)
	ListProviders(ctx context.Context, input ListProvidersCmd) (*ListProvidersResult, error)
	EnableProvider(ctx context.Context, input EnableProviderCmd) (*EnableProviderResult, error)
	DisableProvider(ctx context.Context, input DisableProviderCmd) (*DisableProviderResult, error)
	SetAttributeMapping(ctx context.Context, input SetAttributeMappingCmd) (*SetAttributeMappingResult, error)
	GetAttributeMappings(ctx context.Context, input GetAttributeMappingsCmd) (*GetAttributeMappingsResult, error)
	RemoveAttributeMapping(ctx context.Context, input RemoveAttributeMappingCmd) (*RemoveAttributeMappingResult, error)
}
