package out

import "github.com/google/uuid"

type IAMService interface {
	CheckPermission(userID uuid.UUID, permission string) (bool, error)
}
