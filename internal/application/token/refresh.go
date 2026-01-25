package token

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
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
	tokenPolicyRepo     repo.TokenPolicyRepository
	encryptor           encrypt.Encryptor
	accessTokenService  porttoken.AccessTokenService
	refreshTokenService porttoken.RefreshTokenService
	refreshTokenStore   session.RefreshTokenStore
}

func NewRefreshTokenService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
	accessTokenSvc porttoken.AccessTokenService,
	refreshTokenSvc porttoken.RefreshTokenService,
	refreshTokenStore session.RefreshTokenStore,
) RefreshTokenService {
	return &refreshTokenService{
		tokenPolicyRepo:     tokenPolicyRepo,
		encryptor:           encryptor,
		accessTokenService:  accessTokenSvc,
		refreshTokenService: refreshTokenSvc,
		refreshTokenStore:   refreshTokenStore,
	}
}

var _ RefreshTokenService = (*refreshTokenService)(nil)

func (s *refreshTokenService) Execute(ctx context.Context, cmd RefreshTokenCmd) (*RefreshTokenResult, error) {
	// Get session data from refresh token
	sessionData, err := s.refreshTokenStore.Get(ctx, cmd.RefreshToken)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to get refresh session", err)
	}
	if sessionData == nil {
		return nil, merr.New(merr.ErrUnauthorized, "invalid or expired refresh token", nil)
	}

	// Get token policies
	policyViews, err := s.tokenPolicyRepo.FindViewsByPoolID(ctx, sessionData.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find token policies", err)
	}

	accessPolicyView := policyViews[tokenpolicy.TokenTypeAccess]
	if accessPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "access token policy not found", nil)
	}
	if accessPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for access token", nil)
	}

	refreshPolicyView := policyViews[tokenpolicy.TokenTypeRefresh]
	if refreshPolicyView == nil {
		return nil, merr.New(merr.ErrNotFound, "refresh token policy not found", nil)
	}
	if refreshPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for refresh token", nil)
	}

	// Decrypt signing keys
	accessSecret, err := s.encryptor.Decrypt(accessPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt access signing key", err)
	}
	refreshSecret, err := s.encryptor.Decrypt(refreshPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt refresh signing key", err)
	}

	// Issue access token
	accessSigningKey := porttoken.SigningKey{
		Algorithm: accessPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    accessSecret,
	}
	accessClaims := porttoken.AccessTokenClaims{
		Issuer:   sessionData.Issuer,
		Subject:  sessionData.Subject,
		Audience: sessionData.Audience,
		ClientID: sessionData.ClientID,
		PoolID:   sessionData.PoolID,
		Roles:    sessionData.Roles,
	}
	accessPolicy := porttoken.TokenPolicy{
		TTL: accessPolicyView.TokenPolicy.Duration(),
	}
	accessToken, err := s.accessTokenService.Issue(accessSigningKey, accessClaims, accessPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue access token", err)
	}

	// Issue refresh token
	refreshSigningKey := porttoken.SigningKey{
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    refreshSecret,
	}
	refreshClaims := porttoken.RefreshTokenClaims{
		Subject: sessionData.Subject,
	}
	refreshPolicy := porttoken.TokenPolicy{
		TTL: refreshPolicyView.TokenPolicy.Duration(),
	}
	newRefreshToken, err := s.refreshTokenService.Issue(refreshSigningKey, refreshClaims, refreshPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue refresh token", err)
	}

	// Delete old session
	if err := s.refreshTokenStore.Del(ctx, cmd.RefreshToken); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to delete old refresh session", err)
	}

	// Create new session
	newSessionData := &session.RefreshSessionData{
		Issuer:     sessionData.Issuer,
		Subject:    sessionData.Subject,
		PoolID:     sessionData.PoolID,
		ProviderID: sessionData.ProviderID,
		ClientID:   sessionData.ClientID,
		Audience:   sessionData.Audience,
		Roles:      sessionData.Roles,
		IssuedAt:   time.Now(),
	}
	if err := s.refreshTokenStore.Set(ctx, newRefreshToken, newSessionData); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to save new refresh session", err)
	}

	return &RefreshTokenResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
