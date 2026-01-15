package oidc

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	domainoidc "github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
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
		_, err = s.createUser(ctx, &createUserInput{
			ProviderID:   tx.ProviderID,
			ProviderUID:  providerUID,
			AccessToken:  clientVerifyResult.AccessToken,
			OIDCProvider: oidcProvider,
		})
		if err != nil {
			return nil, err
		}
	}

	// TODO: Issue actual tokens
	return &VerifyCodeResult{
		AccessToken:  "mock_access_token",
		RefreshToken: "mock_refresh_token",
	}, nil
}

type createUserInput struct {
	ProviderID   provider.ProviderID
	ProviderUID  user.ProviderUID
	AccessToken  string
	OIDCProvider *domainoidc.OIDCProvider
}

func (s *service) createUser(ctx context.Context, input *createUserInput) (*user.User, error) {
	// Generate new user ID
	userIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userID := user.NewUserID(userIDStr)
	now := time.Now()

	// Create user
	newUser := user.NewUser(userID, now, now)
	if err := s.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	// Link user with provider
	userProvider := user.NewUserProvider(userID, input.ProviderID, input.ProviderUID, now)
	if err := s.userProviderRepo.Create(ctx, userProvider); err != nil {
		return nil, err
	}

	// Get user info from OIDC provider
	userInfo, err := s.oidcClient.GetUserInfo(ctx, &oidc.GetUserInfoInput{
		AccessToken: input.AccessToken,
		Provider:    input.OIDCProvider,
	})
	if err != nil {
		return nil, err
	}

	// Get attribute mappings for the provider
	attrMappings, err := s.attrMappingRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	// Map claims to user attributes
	for _, mapping := range attrMappings {
		claimValue, ok := userInfo.Claims[mapping.ProviderAttrName()]
		if !ok {
			continue
		}

		// Convert claim value to bytes
		var valueBytes []byte
		switch v := claimValue.(type) {
		case string:
			valueBytes = []byte(v)
		case []byte:
			valueBytes = v
		default:
			// Skip non-string/bytes values for now
			continue
		}

		userAttr := user.NewUserAttribute(
			userID,
			mapping.AttributeID(),
			user.NewAttributeValue(valueBytes),
			now,
			now,
		)
		if err := s.userAttrRepo.Create(ctx, userAttr); err != nil {
			return nil, err
		}
	}

	return newUser, nil
}
