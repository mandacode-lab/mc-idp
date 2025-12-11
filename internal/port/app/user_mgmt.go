package app

type AdminGetUserInput struct {
	UserID string
}

type AdminGetUserResult struct {
	UserID    string
	ServiceID string
	Provider  string
	Nickname  string
	Email     string
	CreatedAt string
	UpdatedAt string
}

type AdminUpdateUserInput struct {
	UserID   string
	Nickname *string
	Email    *string
}

type AdminDeleteUserInput struct {
	UserID string
}

type ListUsersInput struct {
	ServiceID *string
	Provider  *string
	Limit     int
	Offset    int
}

type AdminUserManagement interface {
	Get(input *AdminGetUserInput) (*AdminGetUserResult, error)
	Update(input *AdminUpdateUserInput) error
	Delete(input *AdminDeleteUserInput) error
	List(input *ListUsersInput) ([]*AdminGetUserResult, error)
}
