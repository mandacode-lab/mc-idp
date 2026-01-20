package service

import (
	"context"
)

type IssueStateCmd struct {
	ClientID     string
	ProviderName string
}

type IssueStateResult struct {
	State string
}

type LoginService interface {
	IssueState(ctx context.Context, input IssueStateCmd) (*IssueStateResult, error)
}
