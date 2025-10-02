package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type KakaoOAuth struct {
	client      *http.Client
	tokenURL    string
	userInfoURL string
	authURL     string
}

func NewKakaoOAuth(
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &KakaoOAuth{
		client:      &http.Client{},
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
	}
}

func NewKakaoOAuthWithClient(
	client *http.Client,
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &KakaoOAuth{
		client:      client,
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
	}
}

type KakaoTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type KakaoUserInfo struct {
	ID           int64  `json:"id"`
	ConnectedAt  string `json:"connected_at"`
	Properties   struct {
		Nickname        string `json:"nickname"`
		ProfileImageURL string `json:"profile_image"`
		ThumbnailURL    string `json:"thumbnail_image"`
	} `json:"properties"`
	KakaoAccount struct {
		Email                  string `json:"email"`
		EmailVerified          bool   `json:"is_email_verified"`
		EmailValid             bool   `json:"is_email_valid"`
		ProfileNicknameNeeds   bool   `json:"profile_nickname_needs_agreement"`
		ProfileImageNeedsAgree bool   `json:"profile_image_needs_agreement"`
		Profile                struct {
			Nickname        string `json:"nickname"`
			ProfileImageURL string `json:"profile_image_url"`
			ThumbnailURL    string `json:"thumbnail_image_url"`
		} `json:"profile"`
	} `json:"kakao_account"`
}

func (k *KakaoOAuth) GetAccessToken(ctx context.Context, code string, clientID string, clientSecret []byte, redirectURI string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("client_secret", string(clientSecret))
	data.Set("redirect_uri", redirectURI)
	data.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, "POST", k.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("creating token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("making token request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed with status: %d", resp.StatusCode)
	}

	var tokenResp KakaoTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decoding token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

func (k *KakaoOAuth) GetUserInfo(ctx context.Context, accessToken string) (*out.OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", k.userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating user info request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making user info request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status: %d", resp.StatusCode)
	}

	var kakaoUser KakaoUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&kakaoUser); err != nil {
		return nil, fmt.Errorf("decoding user info response: %w", err)
	}

	rawData, err := json.Marshal(kakaoUser)
	if err != nil {
		return nil, fmt.Errorf("marshaling raw data: %w", err)
	}

	// Try properties.nickname first (legacy), then kakao_account.profile.nickname
	nickname := kakaoUser.Properties.Nickname
	if nickname == "" {
		nickname = kakaoUser.KakaoAccount.Profile.Nickname
	}

	return &out.OAuthUserInfo{
		ProviderID: fmt.Sprintf("%d", kakaoUser.ID),
		Email:      kakaoUser.KakaoAccount.Email,
		Nickname:   nickname,
		RawData:    rawData,
	}, nil
}

func (k *KakaoOAuth) GetAuthURL(ctx context.Context, clientID string, scopes []string, redirectURI string, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(scopes, ","))
	params.Set("state", state)

	return k.authURL + "?" + params.Encode()
}
