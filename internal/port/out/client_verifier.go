package out

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type VerifyClientResult struct {
	ServiceID userval.ServiceID
}

// ClientVerifier defines the interface for verifying client credentials.
type ClientVerifier interface {
	VerifyClient(ctx context.Context, clientID sharedval.ClientAppID, clientSecret []byte) (*VerifyClientResult, error)
}
