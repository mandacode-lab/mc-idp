package token

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/token"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/session"
	porttoken "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

type RefreshTokenCmd struct {
	RefreshToken string
}

type RefreshTokenResult struct {
	AccessToken  string
	RefreshToken string
}

type RefreshTokenService interface {
	Execute(ctx context.Context, cmd RefreshTokenCmd) (*RefreshTokenResult, error)
}

type refreshTokenService struct {
	tokenPolicyRepo   repo.TokenPolicyRepository
	encryptor         encrypt.Encryptor
	tokenIssuer       porttoken.TokenIssuer
	tokenVerifier     porttoken.TokenVerifier
	refreshTokenStore session.RefreshTokenStore
}

func NewRefreshTokenService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
	tokenIssuer porttoken.TokenIssuer,
	tokenVerifier porttoken.TokenVerifier,
	refreshTokenStore session.RefreshTokenStore,
) RefreshTokenService {
	return &refreshTokenService{
		tokenPolicyRepo:   tokenPolicyRepo,
		encryptor:         encryptor,
		tokenIssuer:       tokenIssuer,
		tokenVerifier:     tokenVerifier,
		refreshTokenStore: refreshTokenStore,
	}
}

func (s *refreshTokenService) Execute(ctx context.Context, cmd RefreshTokenCmd) (*RefreshTokenResult, error) {
	// Get token policies first to get the signing key for verification
	// We'll need pool ID, but we don't have it yet. Let's try to verify token without pool info.
	// Actually, we need to get the session first to know which pool to use.
	// But we should verify the token signature first.

	// Get session data from refresh token
	sessionData, err := s.refreshTokenStore.Get(ctx, cmd.RefreshToken)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to get refresh session", err)
	}
	if sessionData == nil {
		return nil, merr.New(merr.ErrUnauthorized, "invalid or expired refresh token", nil)
	}

	// Get token policies for verification
	policyFull, err := s.tokenPolicyRepo.FindFullByPoolID(ctx, sessionData.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to find token policies", err)
	}

	refreshPolicyView := policyFull[tokenpolicy.TokenTypeRefresh]
	if refreshPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "refresh token policy not found", nil)
	}
	if refreshPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternal, "no signing key for refresh token", nil)
	}

	// Verify refresh token signature
	refreshSecret, err := s.encryptor.Decrypt(refreshPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to decrypt refresh signing key", err)
	}

	verificationKey := porttoken.VerificationKey{
		KeyID:     refreshPolicyView.CurrentSigningKey.KID(),
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Key:       refreshPolicyView.CurrentSigningKey.Public(),
	}

	// Verify token and extract claims
	claims, err := s.tokenVerifier.Verify(ctx, token.TokenTypeRefresh, verificationKey, cmd.RefreshToken)
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, "invalid refresh token signature", err)
	}

	// Verify claims match session data
	refreshClaims, ok := claims.(token.RefreshTokenClaims)
	if !ok {
		return nil, merr.New(merr.ErrUnauthorized, "invalid refresh token claims type", nil)
	}

	if refreshClaims.Subject != sessionData.Subject {
		return nil, merr.New(merr.ErrUnauthorized, "refresh token subject mismatch", nil)
	}

	accessPolicyView := policyFull[tokenpolicy.TokenTypeAccess]
	if accessPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "access token policy not found", nil)
	}
	if accessPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternal, "no signing key for access token", nil)
	}

	// Decrypt signing key for access token
	accessSecret, err := s.encryptor.Decrypt(accessPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to decrypt access signing key", err)
	}

	// Issue access token
	accessSigningKey := porttoken.ResolvedSigningKey{
		KeyID:     accessPolicyView.CurrentSigningKey.KID(),
		Algorithm: accessPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    accessSecret,
	}
	accessClaims := token.AccessTokenClaims{
		Issuer:   sessionData.Issuer,
		Subject:  sessionData.Subject,
		Audience: sessionData.Audience,
		ClientID: sessionData.ClientID,
		PoolID:   sessionData.PoolID,
	}
	accessToken, err := s.tokenIssuer.Issue(ctx, accessClaims, accessPolicyView.TokenPolicy, accessSigningKey)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to issue access token", err)
	}

	// Issue new refresh token (reuse the decrypted secret)
	refreshSigningKey := porttoken.ResolvedSigningKey{
		KeyID:     refreshPolicyView.CurrentSigningKey.KID(),
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    refreshSecret,
	}
	newRefreshClaims := token.RefreshTokenClaims{
		Subject: sessionData.Subject,
	}
	newRefreshToken, err := s.tokenIssuer.Issue(ctx, newRefreshClaims, refreshPolicyView.TokenPolicy, refreshSigningKey)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to issue refresh token", err)
	}

	// Delete old session
	if err := s.refreshTokenStore.Del(ctx, cmd.RefreshToken); err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to delete old refresh session", err)
	}

	// Create new session
	newSessionData := &session.RefreshSessionData{
		Issuer:     sessionData.Issuer,
		Subject:    sessionData.Subject,
		PoolID:     sessionData.PoolID,
		ProviderID: sessionData.ProviderID,
		ClientID:   sessionData.ClientID,
		Audience:   sessionData.Audience,
		IssuedAt:   time.Now(),
	}
	if err := s.refreshTokenStore.Set(ctx, newRefreshToken, newSessionData); err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to save new refresh session", err)
	}

	return &RefreshTokenResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
