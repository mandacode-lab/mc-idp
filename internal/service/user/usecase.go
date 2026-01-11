package user

import "context"

type UseCase interface {
	CreateUser(ctx context.Context, input CreateUserInput) (*CreateUserResult, error)
	GetUser(ctx context.Context, input GetUserInput) (*GetUserResult, error)
	UpdateUser(ctx context.Context, input UpdateUserInput) (*UpdateUserResult, error)
	DeleteUser(ctx context.Context, input DeleteUserInput) (*DeleteUserResult, error)
	ListUsers(ctx context.Context, input ListUsersInput) (*ListUsersResult, error)
	SetUserAttribute(ctx context.Context, input SetUserAttributeInput) (*SetUserAttributeResult, error)
	GetUserAttributes(ctx context.Context, input GetUserAttributesInput) (*GetUserAttributesResult, error)
	RemoveUserAttribute(ctx context.Context, input RemoveUserAttributeInput) (*RemoveUserAttributeResult, error)
}
