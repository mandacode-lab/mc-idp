package profile

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// ProfileRepository implements [repo.ProfileRepository].
type ProfileRepository struct {
	client *ent.Client
}

// NewProfileRepository creates a new ProfileRepository.
func NewProfileRepository(client *ent.Client) repo.ProfileRepository {
	return &ProfileRepository{
		client: client,
	}
}
