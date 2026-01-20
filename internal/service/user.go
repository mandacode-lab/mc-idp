package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type CreateUserCmd struct{}

type CreateUserResult struct {
	UserID user.UserID
}

type GetUserCmd struct {
	UserID user.UserID
}

type GetUserResult struct {
	User *user.User
}

type UpdateUserCmd struct {
	UserID user.UserID
	// User entity has no mutable fields besides timestamps
	// This is a placeholder for future fields
}

type UpdateUserResult struct {
	User *user.User
}

type DeleteUserCmd struct {
	UserID user.UserID
}

type DeleteUserResult struct {
	Success bool
}

type ListUsersCmd struct{}

type ListUsersResult struct {
	Users []*user.User
}

type SetUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
	Value       user.AttributeValue
}

type SetUserAttributeResult struct {
	Success bool
}

type GetUserAttributesCmd struct {
	UserID user.UserID
}

type GetUserAttributesResult struct {
	UserAttributes []*user.UserAttribute
}

type RemoveUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
}

type RemoveUserAttributeResult struct {
	Success bool
}

type UserService interface {
	CreateUser(ctx context.Context, input CreateUserCmd) (*CreateUserResult, error)
	GetUser(ctx context.Context, input GetUserCmd) (*GetUserResult, error)
	UpdateUser(ctx context.Context, input UpdateUserCmd) (*UpdateUserResult, error)
	DeleteUser(ctx context.Context, input DeleteUserCmd) (*DeleteUserResult, error)
	ListUsers(ctx context.Context, input ListUsersCmd) (*ListUsersResult, error)
	SetUserAttribute(ctx context.Context, input SetUserAttributeCmd) (*SetUserAttributeResult, error)
	GetUserAttributes(ctx context.Context, input GetUserAttributesCmd) (*GetUserAttributesResult, error)
	RemoveUserAttribute(ctx context.Context, input RemoveUserAttributeCmd) (*RemoveUserAttributeResult, error)
}
