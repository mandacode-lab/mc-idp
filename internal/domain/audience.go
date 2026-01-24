package domain

type Audience string

func (a Audience) String() string {
	return string(a)
}
