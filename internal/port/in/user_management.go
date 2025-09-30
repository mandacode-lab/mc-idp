package in

import (
	"context"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UpdateUserRequest struct {
	UserID     vo.UserPublicID
	Nickname   *string
	Email      *string
}

type GetUserRequest struct {
	UserID vo.UserPublicID
}

type GetUserByPublicIDRequest struct {
	PublicID vo.UserPublicID
}

type DeleteUserRequest struct {
	UserID vo.UserPublicID
}

type ListUserRequest struct {
	ServiceID  *string
	Provider   *vo.Provider
	ProviderID *string
	Limit      int
	Offset     int
	Order      string
}

type UserResponse struct {
	UserInfo
}

type ListUserResponse struct {
	Users []*UserResponse
	Total int
}

type UserManagementUsecase interface {
	UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserResponse, error)
	GetUser(ctx context.Context, req *GetUserRequest) (*UserResponse, error)
	GetUserByPublicID(ctx context.Context, req *GetUserByPublicIDRequest) (*UserResponse, error)
	DeleteUser(ctx context.Context, req *DeleteUserRequest) error
	ListUsers(ctx context.Context, req *ListUserRequest) (*ListUserResponse, error)
	CountUsers(ctx context.Context) (int, error)
}
