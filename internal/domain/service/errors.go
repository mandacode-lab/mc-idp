package service

import "errors"

// Domain service errors - pure business logic errors
var (
	ErrInvalidProvider = errors.New("invalid provider")
	ErrEmptyProviderID = errors.New("provider ID cannot be empty")
	ErrInvalidUserInfo = errors.New("invalid user info")
	ErrNoChanges       = errors.New("no changes detected")
)
