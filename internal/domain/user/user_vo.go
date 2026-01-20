package user

type Subject string

func (s Subject) String() string {
	return string(s)
}

type UserID string

func (u UserID) String() string {
	return string(u)
}

type Role string

func (r Role) String() string {
	return string(r)
}
