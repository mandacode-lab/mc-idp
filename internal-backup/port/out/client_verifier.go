package out

import (
	"context"
)

type VerifyClientResult struct {
	ServiceID string
}

// ClientVerifier defines the interface for verifying client credentials.
type ClientVerifier interface {
	VerifyClient(ctx context.Context, clientID string, clientSecret []byte) (*VerifyClientResult, error)
}
