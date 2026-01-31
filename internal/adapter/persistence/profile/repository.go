package profile

import (
	"github.com/mandacode-lab/mc-idp/ent"
	repo "github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// profileRepository implements [repo.ProfileRepository].
type profileRepository struct {
	client *ent.Client
}

// NewProfileRepository creates a new ProfileRepository.
func NewProfileRepository(client *ent.Client) repo.ProfileRepository {
	return &profileRepository{
		client: client,
	}
}
