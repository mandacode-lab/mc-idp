package usermgmt

import "context"

func (uc *Usecase) CountUsers(ctx context.Context) (int, error) {
	return uc.userQueryRepo.Count(ctx)
}
