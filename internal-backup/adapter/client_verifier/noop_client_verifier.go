package clientverifier

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type NoopClientVerifier struct {
	serviceID string
}

func NewNoopClientVerifier(defaultServiceID string) out.ClientVerifier {
	return &NoopClientVerifier{serviceID: defaultServiceID}
}

func (v *NoopClientVerifier) VerifyClient(ctx context.Context, clientID string, clientSecret []byte) (*out.VerifyClientResult, error) {
	// Always return success with default service ID for development
	return &out.VerifyClientResult{
		ServiceID: v.serviceID,
	}, nil
}
