package out

import (
	"context"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type StateContext struct {
	ClientAppID string
	Provider    vo.Provider
}

type StateService interface {
	GenerateState(ctx context.Context, stateCtx StateContext) (string, error)
	ValidateState(ctx context.Context, state string, stateCtx StateContext) (bool, error)
}
