package in

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type UpdateUserRequest struct {
	UserID     userval.ID
	ProviderID string
}

type GetUserRequest struct {
	UserID userval.ID
}

type GetUserByPublicIDRequest struct {
	PublicID userval.PublicID
}

type DeleteUserRequest struct {
	UserID userval.ID
}

type ListUserRequest struct {
	ServiceID  *userval.ServiceID
	Provider   *shared.Provider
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
}
