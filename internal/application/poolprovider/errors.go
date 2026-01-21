package poolprovider

import "errors"

var (
	ErrAlreadyExists = errors.New("pool-provider already exists")
	ErrNotFound      = errors.New("pool-provider not found")
)
