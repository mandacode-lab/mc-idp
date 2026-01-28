package profile

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// toDomain converts an ent.Profile to a domain profile.Profile
// Note: Requires User edge to be loaded
func toDomain(p *ent.Profile) *profile.Profile {
	if p == nil {
		return nil
	}

	var userID user.UserInternalID
	if p.Edges.User != nil {
		userID = user.UserInternalID(p.Edges.User.ID)
	}

	var email *profile.Email
	if p.Email != nil {
		e := profile.Email(*p.Email)
		email = &e
	}

	var nickname *profile.Nickname
	if p.Nickname != nil {
		n := profile.Nickname(*p.Nickname)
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
		newProfileInternalID(p.ID),
		userID,
		profile.Username(p.Username),
		email,
		p.EmailVerified,
		nickname,
		fullName,
		bio,
		avatarURL,
		p.CreatedAt,
		p.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.Profile to a slice of domain profile.Profile
func toDomainList(profiles []*ent.Profile) []*profile.Profile {
	result := make([]*profile.Profile, len(profiles))
	for i, p := range profiles {
		result[i] = toDomain(p)
	}
	return result
}

func newProfileInternalID(id int64) *profile.ProfileInternalID {
	pid := profile.ProfileInternalID(id)
	return &pid
}
