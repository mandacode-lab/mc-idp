package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
)

type VerifyCodeInput struct {
	State string
	Code  string
}

type VerifyCodeResult struct {
	AccessToken  string
	RefreshToken string
}

func (s *service) VerifyCode(ctx context.Context, input *VerifyCodeInput) (*VerifyCodeResult, error) {
	// Get login transaction from state
	tx, err := s.stateManager.Consume(ctx, input.State)
	if err != nil {
		return nil, err
	}
	// Verify the transaction contains OIDC details
	if tx.OIDC == nil {
		return nil, errors.New("invalid state: missing OIDC transaction details")
	}

	oidcProvider, err := s.oidcRepo.FindByProviderID(ctx, tx.ProviderID)
	if err != nil {
		return nil, err
	}

	// Verify the code with the OIDC provider
	clientVerifyInput := &oidc.VerifyCodeInput{
		Code:     input.Code,
		Provider: oidcProvider,
	}
	clientVerifyResult, err := s.oidcClient.VerifyCode(ctx, clientVerifyInput)
	if err != nil {
		return nil, err
	}
	if clientVerifyResult.IDTokenClaims == nil {
		return nil, errors.New("invalid ID token claims")
	}

	// Find or create the user based on the subject in the ID token claims
	providerUID := user.ProviderUID(clientVerifyResult.IDTokenClaims.Subject)
	userProvider, err := s.userProviderRepo.FindByProviderIDAndProviderUID(ctx, tx.ProviderID, providerUID)
	if err != nil {
		return nil, err
	}
	if userProvider == nil {
		// TODO: Create user if not found
	}

	return &VerifyCodeResult{
		AccessToken:  "mock_access_token",
		RefreshToken: "mock_refresh_token",
	}, nil
}

// TODO: Implement user creation logic
func (s *service) createUserFromOIDCClaims(ctx context.Context, providerID provider.ProviderID, claims *oidc.IDTokenClaims) (*user.User, error) {
	// Get attribute mapping for the provider
	// attrMappings, err := s.attrMappingRepo.FindByProviderID(ctx, providerID)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// userIDStr, err := s.randGen.GenerateUUID()
	// if err != nil {
	// 	return nil, err
	// }
	// userID := user.NewUserID(userIDStr)
	// now := time.Now()
	// newUser := user.NewUser(
	// 	userID,
	// 	now,
	// 	now,
	// )
	return nil, nil
}
