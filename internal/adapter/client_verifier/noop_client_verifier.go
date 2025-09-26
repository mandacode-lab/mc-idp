package clientverifier

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type NoopClientVerifier struct {
	serviceID sharedval.ServiceID
}

func NewNoopClientVerifier(defaultServiceID string) out.ClientVerifier {
	serviceID := sharedval.NewServiceID(defaultServiceID)
	return &NoopClientVerifier{serviceID: serviceID}
}

func (v *NoopClientVerifier) VerifyClient(ctx context.Context, clientID sharedval.SSAMClientID, clientSecret []byte) (*out.VerifyClientResult, error) {
	// Always return success with default service ID for development
	return &out.VerifyClientResult{
		ServiceID: v.serviceID,
	}, nil
}
