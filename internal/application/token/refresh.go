package token

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/session"
	"github.com/mandacode-com/mandacode-idp/internal/port/token"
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
	refreshTokenStore   session.RefreshTokenStore
	tokenPolicyRepo     repo.TokenPolicyRepository
	encryptor           encrypt.Encryptor
	accessTokenService  token.AccessTokenService
	refreshTokenService token.RefreshTokenService
}

func NewRefreshTokenService(
	refreshTokenStore session.RefreshTokenStore,
	tokenPolicyRepo repo.TokenPolicyRepository,
	encryptor encrypt.Encryptor,
	accessTokenSvc token.AccessTokenService,
	refreshTokenSvc token.RefreshTokenService,
) RefreshTokenService {
	return &refreshTokenService{
		refreshTokenStore:   refreshTokenStore,
		tokenPolicyRepo:     tokenPolicyRepo,
		encryptor:           encryptor,
		accessTokenService:  accessTokenSvc,
		refreshTokenService: refreshTokenSvc,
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

	// Find access token policy
	accessTokenType := tokenpolicy.TokenTypeAccess
	accessPolicyViews, err := s.tokenPolicyRepo.FindViewByPoolID(ctx, sessionData.PoolID, repo.ListOptions{Limit: 1}, &repo.TokenPolicyRepositoryListFilter{
		TokenType: &accessTokenType,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find access token policy", err)
	}
	if len(accessPolicyViews) == 0 {
		return nil, merr.New(merr.ErrNotFound, "access token policy not found", nil)
	}
	accessPolicyView := accessPolicyViews[0]
	if accessPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for access token", nil)
	}

	// Decrypt access token signing key
	accessSecret, err := s.encryptor.Decrypt(accessPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt access signing key", err)
	}

	// Issue new access token
	accessTokenClaims := token.AccessTokenClaims{
		Issuer:   sessionData.Issuer,
		Subject:  sessionData.Subject,
		Audience: sessionData.Audience,
		ClientID: sessionData.ClientID,
		PoolID:   sessionData.PoolID,
		Roles:    sessionData.Roles,
	}
	accessTokenSigningKey := token.SigningKey{
		Algorithm: accessPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    accessSecret,
	}
	accessTokenPolicy := token.TokenPolicy{
		TTL: accessPolicyView.TokenPolicy.Duration(),
	}
	accessToken, err := s.accessTokenService.Issue(accessTokenSigningKey, accessTokenClaims, accessTokenPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue access token", err)
	}

	// Find refresh token policy
	refreshTokenType := tokenpolicy.TokenTypeRefresh
	refreshPolicyViews, err := s.tokenPolicyRepo.FindViewByPoolID(ctx, sessionData.PoolID, repo.ListOptions{Limit: 1}, &repo.TokenPolicyRepositoryListFilter{
		TokenType: &refreshTokenType,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find refresh token policy", err)
	}
	if len(refreshPolicyViews) == 0 {
		return nil, merr.New(merr.ErrNotFound, "refresh token policy not found", nil)
	}
	refreshPolicyView := refreshPolicyViews[0]
	if refreshPolicyView.CurrentSigningKey == nil {
		return nil, merr.New(merr.ErrInternalServerError, "no signing key for refresh token", nil)
	}

	// Decrypt refresh token signing key
	refreshSecret, err := s.encryptor.Decrypt(refreshPolicyView.CurrentSigningKey.Secret())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to decrypt refresh signing key", err)
	}

	// Issue new refresh token
	refreshTokenClaims := token.RefreshTokenClaims{
		Subject: sessionData.Subject,
	}
	refreshTokenSigningKey := token.SigningKey{
		Algorithm: refreshPolicyView.CurrentSigningKey.Algorithm(),
		Secret:    refreshSecret,
	}
	refreshTokenPolicy := token.TokenPolicy{
		TTL: refreshPolicyView.TokenPolicy.Duration(),
	}
	newRefreshToken, err := s.refreshTokenService.Issue(refreshTokenSigningKey, refreshTokenClaims, refreshTokenPolicy)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to issue refresh token", err)
	}

	// Delete old session and save new one
	if err := s.refreshTokenStore.Del(ctx, cmd.RefreshToken); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to delete old refresh session", err)
	}

	newSessionData := &session.RefreshSessionData{
		Issuer:   sessionData.Issuer,
		Subject:  sessionData.Subject,
		PoolID:   sessionData.PoolID,
		ClientID: sessionData.ClientID,
		Audience: sessionData.Audience,
		Roles:    sessionData.Roles,
		IssuedAt: time.Now(),
	}
	if err := s.refreshTokenStore.Set(ctx, newRefreshToken, newSessionData); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to save refresh session", err)
	}

	return &RefreshTokenResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
