package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type GetUserCmd struct {
	UserID user.UserID
}

type GetUserResult struct {
	User *user.User
}

type DeleteUserCmd struct {
	UserID user.UserID
}

type DeleteUserResult struct {
	Success bool
}

type ListUsersCmd struct {
	SubjectContains *string
	PoolID          *pool.PoolID
	Limit           int
	Offset          int
}

type ListUsersResult struct {
	Users []*user.User
}

type SetUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
	Value       user.AttributeValue
}

type GetUserAttributesCmd struct {
	UserID user.UserID
}

type GetUserAttributesResult struct {
	UserAttributes map[attr.AttributeID]user.UserAttribute
}

type RemoveUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
}

type UserService interface {
	GetUser(ctx context.Context, input GetUserCmd) (*GetUserResult, error)
	DeleteUser(ctx context.Context, input DeleteUserCmd) (*DeleteUserResult, error)
	ListUsers(ctx context.Context, input ListUsersCmd) (*ListUsersResult, error)
	SetUserAttribute(ctx context.Context, input SetUserAttributeCmd) error
	GetUserAttributes(ctx context.Context, input GetUserAttributesCmd) (*GetUserAttributesResult, error)
	RemoveUserAttribute(ctx context.Context, input RemoveUserAttributeCmd) error
}
