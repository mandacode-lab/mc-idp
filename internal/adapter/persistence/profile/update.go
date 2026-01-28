package profile

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.ProfileRepository].
func (r *ProfileRepository) Update(ctx context.Context, p *profile.Profile) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, p); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.ProfileRepository].
func (r *ProfileRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, p *profile.Profile) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, p)
	}

	return r.update(ctx, entTx, p)
}

// update handles the actual update logic within a transaction
func (r *ProfileRepository) update(ctx context.Context, tx *ent.Tx, p *profile.Profile) error {
	if p.ID() == nil {
		return &profileError{message: "profile ID is required for update"}
	}

	builder := tx.Profile.UpdateOneID(p.ID().Int64()).
		SetUsername(string(p.Username())).
		SetEmailVerified(p.EmailVerified()).
		SetUpdatedAt(time.Now())

	// Optional fields - use SetNull for nil values to clear them
	if p.Email() != nil {
		builder.SetEmail(string(*p.Email()))
	} else {
		builder.ClearEmail()
	}

	if p.Nickname() != nil {
		builder.SetNickname(string(*p.Nickname()))
	} else {
		builder.ClearNickname()
	}

	if p.FullName() != nil {
		builder.SetFullName(string(*p.FullName()))
	} else {
		builder.ClearFullName()
	}

	if p.Bio() != nil {
		builder.SetBio(string(*p.Bio()))
	} else {
		builder.ClearBio()
	}

	if p.AvatarURL() != nil {
		builder.SetAvatarURL(string(*p.AvatarURL()))
	} else {
		builder.ClearAvatarURL()
	}

	_, err := builder.Save(ctx)
	return err
}

// profileError is a simple error type for profile repository errors
type profileError struct {
	message string
}

func (e *profileError) Error() string {
	return e.message
}
