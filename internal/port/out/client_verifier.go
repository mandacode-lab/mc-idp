package out

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type VerifyClientResult struct {
	ServiceID sharedval.ServiceID
}

// ClientVerifier defines the interface for verifying client credentials.
type ClientVerifier interface {
	VerifyClient(ctx context.Context, clientID sharedval.SSAMClientID, clientSecret []byte) (*VerifyClientResult, error)
}
