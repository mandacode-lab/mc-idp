package user

type Subject string

func NewSubject(subject string) Subject {
	return Subject(subject)
}

func (s Subject) String() string {
	return string(s)
}

type UserID string

func NewUserID(id string) UserID {
	return UserID(id)
}

func (u UserID) String() string {
	return string(u)
}
