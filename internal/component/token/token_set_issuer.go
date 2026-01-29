package token

import (
	"context"
	"errors"
	"fmt"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/token"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

type IssueTokenSetInput struct {
	Issuer    pool.Issuer
	Subject   user.Subject
	PoolID    pool.PoolID
	ClientID  client.ClientID
	Audiences []client.Audience
}

type IssueTokenSetResult struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
}

type TokenSetIssuerComponent interface {
	IssueTokenSet(ctx context.Context, input *IssueTokenSetInput) (*IssueTokenSetResult, error)
}

type tokenSetIssuerComponent struct {
	tokenIssuer tokenport.TokenIssuer

	tokenPolicyRepo repo.TokenPolicyRepository
	encryptor       encrypt.Encryptor
}

// IssueTokenSet implements [TokenSetIssuerComponent].
func (t *tokenSetIssuerComponent) IssueTokenSet(
	ctx context.Context,
	input *IssueTokenSetInput,
) (*IssueTokenSetResult, error) {
	// Validate input
	if err := t.validateInput(input); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	// Fetch all token policies for the pool
	fullPolicies, err := t.tokenPolicyRepo.FindFullByPoolID(ctx, input.PoolID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch token policies: %w", err)
	}

	// Issue Access Token
	accessToken, err := t.issueAccessToken(ctx, input, fullPolicies)
	if err != nil {
		return nil, fmt.Errorf("failed to issue access token: %w", err)
	}

	// Issue Refresh Token
	refreshToken, err := t.issueRefreshToken(ctx, input, fullPolicies)
	if err != nil {
		return nil, fmt.Errorf("failed to issue refresh token: %w", err)
	}

	// Issue ID Token
	idToken, err := t.issueIDToken(ctx, input, fullPolicies)
	if err != nil {
		return nil, fmt.Errorf("failed to issue ID token: %w", err)
	}

	return &IssueTokenSetResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IDToken:      idToken,
	}, nil
}

func (t *tokenSetIssuerComponent) validateInput(input *IssueTokenSetInput) error {
	if input == nil {
		return errors.New("input is nil")
	}
	if input.Issuer == "" {
		return errors.New("issuer is required")
	}
	if input.Subject == "" {
		return errors.New("subject is required")
	}
	if input.PoolID == "" {
		return errors.New("pool ID is required")
	}
	if input.ClientID == "" {
		return errors.New("client ID is required")
	}
	return nil
}

func (t *tokenSetIssuerComponent) issueAccessToken(
	ctx context.Context,
	input *IssueTokenSetInput,
	fullPolicies map[tokenpolicy.TokenType]*repo.FullTokenPolicy,
) (string, error) {
	fullPolicy, ok := fullPolicies[tokenpolicy.TokenTypeAccess]
	if !ok || fullPolicy == nil {
		return "", errors.New("access token policy not found")
	}

	if fullPolicy.CurrentSigningKey == nil {
		return "", errors.New("access token signing key not configured")
	}

	resolvedKey, err := t.resolveSigningKey(fullPolicy.CurrentSigningKey)
	if err != nil {
		return "", err
	}

	claims := token.AccessTokenClaims{
		Issuer:   input.Issuer,
		Subject:  input.Subject,
		PoolID:   input.PoolID,
		ClientID: input.ClientID,
		Audience: input.Audiences,
	}

	token, err := t.tokenIssuer.Issue(ctx, claims, fullPolicy.TokenPolicy, resolvedKey)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (t *tokenSetIssuerComponent) issueRefreshToken(
	ctx context.Context,
	input *IssueTokenSetInput,
	fullPolicies map[tokenpolicy.TokenType]*repo.FullTokenPolicy,
) (string, error) {
	fullPolicy, ok := fullPolicies[tokenpolicy.TokenTypeRefresh]
	if !ok || fullPolicy == nil {
		return "", errors.New("refresh token policy not found")
	}

	if fullPolicy.CurrentSigningKey == nil {
		return "", errors.New("refresh token signing key not configured")
	}

	resolvedKey, err := t.resolveSigningKey(fullPolicy.CurrentSigningKey)
	if err != nil {
		return "", err
	}

	claims := token.RefreshTokenClaims{
		Subject: input.Subject,
	}

	token, err := t.tokenIssuer.Issue(ctx, claims, fullPolicy.TokenPolicy, resolvedKey)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (t *tokenSetIssuerComponent) issueIDToken(
	ctx context.Context,
	input *IssueTokenSetInput,
	fullPolicies map[tokenpolicy.TokenType]*repo.FullTokenPolicy,
) (string, error) {
	fullPolicy, ok := fullPolicies[tokenpolicy.TokenTypeID]
	if !ok || fullPolicy == nil {
		return "", errors.New("ID token policy not found")
	}

	if fullPolicy.CurrentSigningKey == nil {
		return "", errors.New("ID token signing key not configured")
	}

	resolvedKey, err := t.resolveSigningKey(fullPolicy.CurrentSigningKey)
	if err != nil {
		return "", err
	}

	claims := token.IDTokenClaims{
		Issuer:   input.Issuer,
		Subject:  input.Subject,
		PoolID:   input.PoolID,
		ClientID: input.ClientID,
		Audience: input.Audiences,
	}

	token, err := t.tokenIssuer.Issue(ctx, claims, fullPolicy.TokenPolicy, resolvedKey)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (t *tokenSetIssuerComponent) resolveSigningKey(
	signingKey *signingkey.SigningKey,
) (tokenport.ResolvedSigningKey, error) {
	secret, err := t.encryptor.Decrypt(signingKey.Secret().Bytes())
	if err != nil {
		return tokenport.ResolvedSigningKey{}, fmt.Errorf("failed to decrypt signing key secret: %w", err)
	}

	return tokenport.ResolvedSigningKey{
		KeyID:     signingKey.KID(),
		Algorithm: signingKey.Algorithm(),
		Secret:    secret,
	}, nil
}

func NewTokenSetIssuerComponent(
	tokenIssuer tokenport.TokenIssuer,
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
) TokenSetIssuerComponent {
	return &tokenSetIssuerComponent{
		tokenIssuer:     tokenIssuer,
		tokenPolicyRepo: tokenPolicyRepo,
		encryptor:       encryptor,
	}
}
