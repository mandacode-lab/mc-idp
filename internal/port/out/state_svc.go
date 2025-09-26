package out

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type StateContext struct {
	ClientAppID sharedval.SSAMClientID
	Provider    sharedval.Provider
}

type StateService interface {
	GenerateState(ctx context.Context, stateCtx StateContext) (string, error)
	ValidateState(ctx context.Context, state string, stateCtx StateContext) bool
}
