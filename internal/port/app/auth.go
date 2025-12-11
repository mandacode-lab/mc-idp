package app

type IssueCodeWithOauthCodeInput struct {
	ServiceId   string
	Provider    string
	Code        string
	RedirectUri string
}

type IssueCodeWithOauthCodeResult struct {
	Code string
}

type LoginWithCodeInput struct {
	Code string
}

type LoginWithCodeResult struct {
	AccessToken  string
	RefreshToken string
}

type RevokeTokenInput struct {
	AccessToken string
}

type RefreshTokenInput struct {
	RefreshToken string
}

type RefreshTokenResult struct {
	AccessToken  string
	RefreshToken string
}

type GetLoginUrlInput struct {
	Provider     string
	ClientId     string // SSAM Client ID
	ClientSecret string // SSAM Client Secret
}

type Auth interface {
	IssueCodeWithOauthCode(input *IssueCodeWithOauthCodeInput) (*IssueCodeWithOauthCodeResult, error)
	LoginWithCode(input *LoginWithCodeInput) (*LoginWithCodeResult, error)
	RevokeToken(input *RevokeTokenInput) error
	RefreshToken(input *RefreshTokenInput) (*RefreshTokenResult, error)
	GetLoginUrl(input *GetLoginUrlInput) (string, error)
}
