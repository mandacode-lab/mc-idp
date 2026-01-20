package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type IssueStateCmd struct {
	ClientID     client.ClientID
	ProviderName provider.ProviderName
}

type IssueStateResult struct {
	State string
}

type LoginService interface {
	IssueState(ctx context.Context, input IssueStateCmd) (*IssueStateResult, error)
}
