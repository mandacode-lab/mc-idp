package in

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type UpdateUserRequest struct {
	UserID     userval.PublicID
	Nickname   *string
	Email      *string
}

type GetUserRequest struct {
	UserID userval.PublicID
}

type GetUserByPublicIDRequest struct {
	PublicID userval.PublicID
}

type DeleteUserRequest struct {
	UserID userval.PublicID
}

type ListUserRequest struct {
	ServiceID  *sharedval.ServiceID
	Provider   *sharedval.Provider
	ProviderID *userval.ProviderID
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
}
