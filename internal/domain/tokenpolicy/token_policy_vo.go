package tokenpolicy

type InternalTokenPolicyID string

func (i InternalTokenPolicyID) String() string {
	return string(i)
}

type TokenPolicyID string

func (tp TokenPolicyID) String() string {
	return string(tp)
}

type TokenPolicyName string

func (tp TokenPolicyName) String() string {
	return string(tp)
}

type TokenType string

func (tt TokenType) String() string {
	return string(tt)
}

const (
	TokenTypeAccess  TokenType = "ACCESS"
	TokenTypeID      TokenType = "ID"
	TokenTypeRefresh TokenType = "REFRESH"
)

func (tt TokenType) Values() []string {
	return []string{
		string(TokenTypeAccess),
		string(TokenTypeID),
		string(TokenTypeRefresh),
	}
}

type Audience string

func (a Audience) String() string {
	return string(a)
}
