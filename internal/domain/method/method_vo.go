package method

type MethodID string

func NewMethodID(id string) MethodID {
	return MethodID(id)
}

func (m MethodID) String() string {
	return string(m)
}

type MethodPath string

func NewMethodPath(path string) MethodPath {
	return MethodPath(path)
}

func (p MethodPath) String() string {
	return string(p)
}

type MethodName string

func NewMethodName(name string) MethodName {
	return MethodName(name)
}

func (n MethodName) String() string {
	return string(n)
}

type MethodType string

const (
	MethodTypeOAuth    MethodType = "oauth"
	MethodTypeUserPass MethodType = "userpass"
)

func (t MethodType) Values() []string {
	return []string{
		string(MethodTypeOAuth),
		string(MethodTypeUserPass),
	}
}
