package out

import (
	"context"
)

type (
	Resource string
	Action   string
)

const (
	ResourceIDP Resource = "identity_provider"
)

const (
	ActionRead   Action = "read"
	ActionWrite  Action = "write"
	ActionDelete Action = "delete"
)

type Permission struct {
	Resource Resource
	Action   Action
	Context  map[string]any
}

func (p Permission) Validate() bool {
	validResources := map[Resource]bool{
		ResourceIDP: true,
	}

	validActions := map[Action]bool{
		ActionRead:   true,
		ActionWrite:  true,
		ActionDelete: true,
	}

	return validResources[p.Resource] && validActions[p.Action]
}

type PermissionAllowInfo struct {
	Allowed  bool
	Policy   string
	Version  string
}

type IAMService interface {
	HasPermission(ctx context.Context, userID string, permission Permission, basicClientAuth string) (PermissionAllowInfo, error)
}
