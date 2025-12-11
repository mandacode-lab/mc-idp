package user

type Nickname string

func NewNickname(nickname string) Nickname {
	return Nickname(nickname)
}

func (n Nickname) String() string {
	return string(n)
}

type Email string

func NewEmail(email string) Email {
	return Email(email)
}

func (e Email) String() string {
	return string(e)
}
