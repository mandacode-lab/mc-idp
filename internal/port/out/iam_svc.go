package out

import (
	"context"
)

type (
	Resource string
	Action   string
)

const (
	ResourceIDPOAuth       Resource = "mrn:idp:OAuth"
	ResourceIDPOAuthClient Resource = "mrn:idp:OAuthClient"
	ResourceIDPUser        Resource = "mrn:idp:User"
)

const (
	ActionRead   Action = "idp:read"
	ActionWrite  Action = "idp:write"
	ActionDelete Action = "idp:delete"
)

type Permission struct {
	Resource Resource
	Action   Action
	Context  map[string]any
}

func (p Permission) Validate() bool {
	validResources := map[Resource]bool{
		ResourceIDPOAuth:       true,
		ResourceIDPOAuthClient: true,
		ResourceIDPUser:        true,
	}

	validActions := map[Action]bool{
		ActionRead:   true,
		ActionWrite:  true,
		ActionDelete: true,
	}

	return validResources[p.Resource] && validActions[p.Action]
}

type IAMService interface {
	HasPermission(ctx context.Context, userID string, permission Permission, basicClientAuth string) (bool, error)
}
