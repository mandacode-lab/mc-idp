package out

import "context"

type VerifyClientResult struct {
	ServiceID string
	Verified  bool
}

// ClientAccessService defines the interface for verifying client credentials.
type ClientAccessService interface {
	VerifyClient(ctx context.Context, clientID, clientSecret string) (*VerifyClientResult, error)
}
