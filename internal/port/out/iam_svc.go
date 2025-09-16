package out

import (
	"context"
)

type (
	Resource string
	Action   string
)

const (
	ResourceUser    Resource = "user"
	ResourceProject Resource = "project"
	ResourceFile    Resource = "file"
	ResourceSystem  Resource = "system"
)

const (
	ActionRead   Action = "read"
	ActionWrite  Action = "write"
	ActionDelete Action = "delete"
	ActionManage Action = "manage"
)

type Permission struct {
	Resource Resource
	Action   Action
	Context  map[string]any
}

func (p Permission) Validate() bool {
	validResources := map[Resource]bool{
		ResourceUser:    true,
		ResourceProject: true,
		ResourceFile:    true,
		ResourceSystem:  true,
	}

	validActions := map[Action]bool{
		ActionRead:   true,
		ActionWrite:  true,
		ActionDelete: true,
		ActionManage: true,
	}

	return validResources[p.Resource] && validActions[p.Action]
}

type IAMService interface {
	CheckPermission(ctx context.Context, token string, permission Permission) (bool, error)
}
