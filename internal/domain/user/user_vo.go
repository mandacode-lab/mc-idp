package user

type UserInternalID string

func (i UserInternalID) String() string {
	return string(i)
}

type Subject string

func (s Subject) String() string {
	return string(s)
}

type Role string

func (r Role) String() string {
	return string(r)
}
