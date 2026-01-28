package profile

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	entprofile "github.com/mandacode-com/mandacode-idp/ent/profile"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.ProfileRepository].
func (r *ProfileRepository) Create(ctx context.Context, p *profile.Profile) (*profile.Profile, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, p)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Reload with User edge
	created, err = r.client.Profile.Query().
		Where(entprofile.IDEQ(created.ID)).
		WithUser().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// CreateTx implements [repo.ProfileRepository].
func (r *ProfileRepository) CreateTx(ctx context.Context, repoTx repo.Tx, p *profile.Profile) (*profile.Profile, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, p)
	}

	created, err := r.create(ctx, entTx, p)
	if err != nil {
		return nil, err
	}

	// Reload with User edge
	created, err = entTx.Profile.Query().
		Where(entprofile.IDEQ(created.ID)).
		WithUser().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// create handles the actual creation logic within a transaction
func (r *ProfileRepository) create(ctx context.Context, tx *ent.Tx, p *profile.Profile) (*ent.Profile, error) {
	now := time.Now()

	builder := tx.Profile.Create().
		SetUsername(string(p.Username())).
		SetEmailVerified(p.EmailVerified()).
		SetUserID(p.UserID().Int64()).
		SetCreatedAt(now).
		SetUpdatedAt(now)

	// Optional fields
	if p.Email() != nil {
		builder.SetEmail(string(*p.Email()))
	}
	if p.Nickname() != nil {
		builder.SetNickname(string(*p.Nickname()))
	}
	if p.FullName() != nil {
		builder.SetFullName(string(*p.FullName()))
	}
	if p.Bio() != nil {
		builder.SetBio(string(*p.Bio()))
	}
	if p.AvatarURL() != nil {
		builder.SetAvatarURL(string(*p.AvatarURL()))
	}

	return builder.Save(ctx)
}
