package method

type OAuthProvider string

const (
	OAuthProviderGoogle OAuthProvider = "google"
	OAuthProviderApple  OAuthProvider = "apple"
	OAuthProviderNaver  OAuthProvider = "naver"
	OAuthProviderKakao  OAuthProvider = "kakao"
)

func (p OAuthProvider) Values() []string {
	return []string{
		string(OAuthProviderGoogle),
		string(OAuthProviderApple),
		string(OAuthProviderNaver),
		string(OAuthProviderKakao),
	}
}

type OAuthClientID string

func NewOAuthClientID(clientID string) OAuthClientID {
	return OAuthClientID(clientID)
}

func (c OAuthClientID) String() string {
	return string(c)
}

type OAuthClientSecret string

func NewOAuthClientSecret(secret string) OAuthClientSecret {
	return OAuthClientSecret(secret)
}

func (c OAuthClientSecret) String() string {
	return string(c)
}
