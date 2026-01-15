package login

import "context"

type UseCase interface {
	IssueState(ctx context.Context, input *IssueStateInput) (*IssueStateResult, error)
}
