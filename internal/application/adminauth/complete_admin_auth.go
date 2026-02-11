package adminauth

import (
	"context"
	"fmt"
	"time"

	portoauth "github.com/mandacode-lab/mc-idp/internal/port/admin/oauth"
	adminsessionport "github.com/mandacode-lab/mc-idp/internal/port/admin/session"
	"github.com/mandacode-lab/mc-idp/internal/port/rand"
)

type CompleteAdminAuthCmd struct {
	Code string
}

type CompleteAdminAuthResult struct {
	SessionID string
}

type CompleteAdminAuthService interface {
	Execute(ctx context.Context, cmd CompleteAdminAuthCmd) (*CompleteAdminAuthResult, error)
}

type completeAdminAuthService struct {
	oauthService      portoauth.OAuthService
	adminSessionStore adminsessionport.AdminSessionStore
	adminSessionTTL   time.Duration
	rand              rand.Generator
}

func NewCompleteAdminAuthService(
	oauthService portoauth.OAuthService,
	adminSessionStore adminsessionport.AdminSessionStore,
	adminSessionTTL time.Duration,
	rand rand.Generator,
) CompleteAdminAuthService {
	return &completeAdminAuthService{
		oauthService:      oauthService,
		adminSessionStore: adminSessionStore,
		adminSessionTTL:   adminSessionTTL,
		rand:              rand,
	}
}

func (s *completeAdminAuthService) Execute(ctx context.Context, cmd CompleteAdminAuthCmd) (*CompleteAdminAuthResult, error) {
	// Exchange code for tokens
	tokenResult, err := s.oauthService.ExchangeCode(ctx, cmd.Code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Get user info
	userInfo, err := s.oauthService.GetUserInfo(ctx, tokenResult.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Generate session ID
	sessionID, err := s.rand.GenerateRandomString(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	// Create admin session
	now := time.Now()
	adminSession := &adminsessionport.AdminSession{
		Subject:  userInfo.Sub,
		IssuedAt: now,
	}

	// Save session
	if err := s.adminSessionStore.Set(ctx, sessionID, adminSession); err != nil {
		return nil, fmt.Errorf("failed to save admin session: %w", err)
	}

	return &CompleteAdminAuthResult{
		SessionID: sessionID,
	}, nil
}
