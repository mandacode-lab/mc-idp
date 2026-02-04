package profile

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/profile"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

// toDomain converts an ent.Profile to a domain profile.Profile
// Note: Requires User edge to be loaded
func toDomain(p *ent.Profile) (*profile.Profile, error) {
	if p == nil {
		return nil, fmt.Errorf("profile entity is nil")
	}

	internalID, err := profile.NewProfileInternalID(p.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid profile id: %w", err)
	}

	userID, err := user.NewUserInternalID(p.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	username, err := profile.NewUsername(p.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid username: %w", err)
	}

	var email *profile.Email
	if p.Email != nil {
		e := profile.Email(*p.Email)
		email = &e
	}

	var nickname *profile.Nickname
	if p.Nickname != nil {
		n, err := profile.NewNickname(*p.Nickname)
		if err != nil {
			return nil, fmt.Errorf("invalid nickname: %w", err)
		}
		nickname = &n
	}

	var fullName *profile.FullName
	if p.FullName != nil {
		f := profile.FullName(*p.FullName)
		fullName = &f
	}

	var bio *profile.Bio
	if p.Bio != nil {
		b := profile.Bio(*p.Bio)
		bio = &b
	}

	var avatarURL *profile.AvatarURL
	if p.AvatarURL != nil {
		a := profile.AvatarURL(*p.AvatarURL)
		avatarURL = &a
	}

	return profile.NewProfile(
		&internalID,
		userID,
		username,
		email,
		p.EmailVerified,
		nickname,
		fullName,
		bio,
		avatarURL,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.Profile to a slice of domain profile.Profile
func toDomainList(profiles []*ent.Profile) ([]*profile.Profile, error) {
	result := make([]*profile.Profile, 0, len(profiles))
	for _, p := range profiles {
		domain, err := toDomain(p)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}
