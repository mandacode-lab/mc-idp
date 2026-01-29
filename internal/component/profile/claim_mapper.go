package profile

import (
	"context"
	"errors"
	"fmt"

	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	"github.com/mandacode-com/mandacode-idp/internal/port/cast"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type MapClaimsInput struct {
	Profile     *profile.Profile // Profile to update
	Claims      map[string]any
	Definitions map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition
}

type MapClaimsResult struct {
	Profile *profile.Profile
}

type ClaimMapperComponent interface {
	MapClaims(ctx context.Context, input *MapClaimsInput) error
	MapClaimsTx(ctx context.Context, tx repo.Tx, input *MapClaimsInput) error
}

type claimMapperComponent struct {
	profileRepo repo.ProfileRepository
	txManager   repo.TxManager
	cast        cast.Cast
}

// MapClaims implements [ClaimMapperComponent].
func (c *claimMapperComponent) MapClaims(ctx context.Context, input *MapClaimsInput) error {
	return c.txManager.WithTx(ctx, func(tx repo.Tx) error {
		return c.MapClaimsTx(ctx, tx, input)
	})
}

// MapClaimsTx implements [ClaimMapperComponent].
func (c *claimMapperComponent) MapClaimsTx(ctx context.Context, tx repo.Tx, input *MapClaimsInput) error {
	if input.Profile == nil {
		return errors.New("input profile is nil")
	}
	if input.Claims == nil {
		return errors.New("input claims is nil")
	}
	if input.Definitions == nil {
		return errors.New("input definitions is nil")
	}
	if input.Profile.ID() == nil {
		return errors.New("input profile ID is nil")
	}
	prof := input.Profile

	for claimKey, claimDef := range input.Definitions {
		claimValue, ok := input.Claims[claimKey.String()]
		if !ok {
			// Claim not present, skip
			continue
		}

		switch claimDef.ClaimTarget() {
		case poolprovider.ClaimTargetUsername:
			usernameStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid username claim value: %w", err)
			}
			username, err := profile.NewUsername(usernameStr)
			if err != nil {
				return fmt.Errorf("invalid username claim value: %w", err)
			}
			prof.UpdateUsername(username)
		case poolprovider.ClaimTargetEmail:
			emailStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid email claim value: %w", err)
			}
			email, err := profile.NewEmail(emailStr)
			if err != nil {
				return fmt.Errorf("invalid email claim value: %w", err)
			}
			prof.UpdateEmail(&email)
		case poolprovider.ClaimTargetEmailVerified:
			boolVal, err := c.cast.ToBool(claimValue)
			if err != nil {
				return fmt.Errorf("invalid email verified claim value: %w", err)
			}
			prof.UpdateEmailVerified(boolVal)
		case poolprovider.ClaimTargetNickname:
			nicknameStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid nickname claim value: %w", err)
			}
			nickname, err := profile.NewNickname(nicknameStr)
			if err != nil {
				return fmt.Errorf("invalid nickname claim value: %w", err)
			}
			prof.UpdateNickname(&nickname)
		case poolprovider.ClaimTargetFullName:
			fullNameStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid full name claim value: %w", err)
			}
			fullName, err := profile.NewFullName(fullNameStr)
			if err != nil {
				return fmt.Errorf("invalid full name claim value: %w", err)
			}
			prof.UpdateFullName(&fullName)
		case poolprovider.ClaimTargetBio:
			bioStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid bio claim value: %w", err)
			}
			bio, err := profile.NewBio(bioStr)
			if err != nil {
				return fmt.Errorf("invalid bio claim value: %w", err)
			}
			prof.UpdateBio(&bio)
		case poolprovider.ClaimTargetAvatarURL:
			avatarURLStr, err := c.cast.ToString(claimValue)
			if err != nil {
				return fmt.Errorf("invalid avatar URL claim value: %w", err)
			}
			avatarURL, err := profile.NewAvatarURL(avatarURLStr)
			if err != nil {
				return fmt.Errorf("invalid avatar URL claim value: %w", err)
			}
			prof.UpdateAvatarURL(&avatarURL)
		case poolprovider.ClaimTargetCustom:
			// Custom claims are not stored in profile
			continue
		default:
			return fmt.Errorf("unsupported claim target: %s", claimDef.ClaimTarget())
		}
	}
	// Save updated profile
	if err := c.profileRepo.UpdateTx(ctx, tx, prof); err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}
	return nil
}

func NewClaimMapperComponent(
	profileRepo repo.ProfileRepository,
	txManager repo.TxManager,
) ClaimMapperComponent {
	return &claimMapperComponent{
		profileRepo: profileRepo,
		txManager:   txManager,
	}
}
