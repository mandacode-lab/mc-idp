package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

type VerifyClientResult struct {
	ServiceID string
	Verified  bool
}

// ClientAccessService defines the interface for verifying client credentials.
type ClientAccessService interface {
	VerifyClient(ctx context.Context, clientID shared.ClientAppID, clientSecret []byte) (*VerifyClientResult, error)
}
