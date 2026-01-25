package oidc

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	portoidc "github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"golang.org/x/oauth2"
)

type Provider struct{}

func NewProvider() *Provider {
	return &Provider{}
}

var _ portoidc.OIDCProvider = (*Provider)(nil)

func (p *Provider) ExchangeCode(ctx context.Context, input *portoidc.ExchangeCodeInput) (*portoidc.ExchangeCodeResult, error) {
	// Create OIDC provider for discovery
	oidcProvider, err := oidc.NewProvider(ctx, input.IssureURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to create OIDC provider: %w", err)
	}

	// Get client secret bytes
	clientSecretBytes, err := input.ClientSecret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to read client secret: %w", err)
	}

	// Configure OAuth2
	oauth2Config := &oauth2.Config{
		ClientID:     input.ClientID.String(),
		ClientSecret: string(clientSecretBytes),
		RedirectURL:  input.RedirectURI.String(),
		Endpoint:     oidcProvider.Endpoint(),
		Scopes:       toStringSlice(input.Scopes),
	}

	// Exchange code for tokens
	var opts []oauth2.AuthCodeOption
	if input.CodeVerifier != nil && *input.CodeVerifier != "" {
		opts = append(opts, oauth2.SetAuthURLParam("code_verifier", *input.CodeVerifier))
	}

	oauth2Token, err := oauth2Config.Exchange(ctx, input.Code, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Extract ID token
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token in token response")
	}

	// Verify ID token
	verifier := oidcProvider.Verifier(&oidc.Config{
		ClientID: input.ClientID.String(),
	})

	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify id_token: %w", err)
	}

	// Extract claims
	var claims map[string]any
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	// Build result
	providerUID, err := userprovider.NewProviderUID(idToken.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid provider UID: %w", err)
	}

	result := &portoidc.ExchangeCodeResult{
		Subject:     providerUID,
		AccessToken: oauth2Token.AccessToken,
		IDToken:     rawIDToken,
		Claims:      claims,
	}

	if oauth2Token.RefreshToken != "" {
		result.RefreshToken = &oauth2Token.RefreshToken
	}

	return result, nil
}

func toStringSlice(scopes []provider.Scope) []string {
	result := make([]string, len(scopes))
	for i, s := range scopes {
		result[i] = s.String()
	}
	return result
}
