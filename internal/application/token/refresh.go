package token

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/token"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/crypto"
	"github.com/mandacode-lab/mc-idp/internal/port/encoder"
	"github.com/mandacode-lab/mc-idp/internal/port/encrypt"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	"github.com/mandacode-lab/mc-idp/internal/port/session"
	porttoken "github.com/mandacode-lab/mc-idp/internal/port/token"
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
	tokenPolicyRepo  repo.TokenPolicyRepository
	encryptor        encrypt.Encryptor
	tokenIssuer      porttoken.TokenIssuer
	tokenVerifier    porttoken.TokenVerifier
	userSessionStore session.UserSessionStore
	hasher           crypto.Hasher
	encoder          encoder.Encoder
}

func NewRefreshTokenService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
	tokenIssuer porttoken.TokenIssuer,
	tokenVerifier porttoken.TokenVerifier,
	userSessionStore session.UserSessionStore,
	hasher crypto.Hasher,
	encoder encoder.Encoder,
) RefreshTokenService {
	return &refreshTokenService{
		tokenPolicyRepo:  tokenPolicyRepo,
		encryptor:        encryptor,
		tokenIssuer:      tokenIssuer,
		tokenVerifier:    tokenVerifier,
		userSessionStore: userSessionStore,
		hasher:           hasher,
		encoder:          encoder,
	}
}

func (s *refreshTokenService) Execute(ctx context.Context, cmd RefreshTokenCmd) (*RefreshTokenResult, error) {
	// Hash refresh token to get session ID
	hash, err := s.hasher.Hash([]byte(cmd.RefreshToken))
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to hash refresh token", err)
	}
	sessionID := s.encoder.EncodeToString(hash)

	// Get session by session ID
	sessionData, err := s.userSessionStore.Get(ctx, sessionID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to get user session", err)
	}
	if sessionData == nil {
		return nil, merr.New(merr.ErrUnauthorized, "invalid or expired session", nil)
	}

	// Verify the stored refresh token matches
	if sessionData.RefreshToken != cmd.RefreshToken {
		return nil, merr.New(merr.ErrUnauthorized, "refresh token mismatch", nil)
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

	// Issue new refresh token with the same session ID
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

	// Update session with new refresh token (session ID remains the same)
	sessionData.RefreshToken = newRefreshToken
	if err := s.userSessionStore.Set(ctx, sessionData.SessionID, sessionData); err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to update user session", err)
	}

	return &RefreshTokenResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
