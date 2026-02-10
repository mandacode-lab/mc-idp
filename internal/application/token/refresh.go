package token

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-lab/mc-idp/internal/domain/token"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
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
}

func NewRefreshTokenService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
	tokenIssuer porttoken.TokenIssuer,
	tokenVerifier porttoken.TokenVerifier,
	userSessionStore session.UserSessionStore,
) RefreshTokenService {
	return &refreshTokenService{
		tokenPolicyRepo:  tokenPolicyRepo,
		encryptor:        encryptor,
		tokenIssuer:      tokenIssuer,
		tokenVerifier:    tokenVerifier,
		userSessionStore: userSessionStore,
	}
}

func (s *refreshTokenService) Execute(ctx context.Context, cmd RefreshTokenCmd) (*RefreshTokenResult, error) {
	// Verify refresh token signature first and extract claims to get session ID
	// We need to get pool info from the token, so we'll decode without full verification first
	// to get the pool ID, then do proper verification

	// Decode token to get session ID (without signature verification yet)
	// We'll need to extract session ID from the token to get the session data
	// which contains the pool ID needed for verification

	// For now, we'll verify the token and extract claims in one step
	// But we need pool policies first, which we don't have yet...
	// This is a chicken-and-egg problem.

	// Solution: Extract session ID from token without full verification,
	// then get session, then verify token properly

	// Parse token to get session ID (this is NOT secure verification, just extraction)
	sessionID, err := s.extractSessionIDFromToken(cmd.RefreshToken)
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, "failed to extract session ID from token", err)
	}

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

	// Verify session ID matches
	if refreshClaims.SessionID != sessionData.SessionID {
		return nil, merr.New(merr.ErrUnauthorized, "refresh token session ID mismatch", nil)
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
		SessionID: sessionData.SessionID,
		Subject:   sessionData.Subject,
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

// extractSessionIDFromToken extracts session ID from a JWT token without verifying the signature
// This is only safe because we'll verify the signature later using the session data
func (s *refreshTokenService) extractSessionIDFromToken(tokenString string) (string, error) {
	// Parse token without verification (unsafe parsing, we'll verify later)
	parser := jwt.NewParser()
	token, _, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return "", merr.New(merr.ErrInternal, "failed to parse token", err)
	}

	// Extract claims
	claimsMap, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", merr.New(merr.ErrInternal, "invalid token claims", nil)
	}

	// Extract session ID from claims
	sessionID, ok := claimsMap["sid"].(string)
	if !ok || sessionID == "" {
		return "", merr.New(merr.ErrUnauthorized, "session ID not found in token", nil)
	}

	return sessionID, nil
}
