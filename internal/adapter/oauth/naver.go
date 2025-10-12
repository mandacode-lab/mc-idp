package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type NaverOAuth struct {
	client      *http.Client
	tokenURL    string
	userInfoURL string
	authURL     string
	jwksURL     string
	issuer      string
}

func NewNaverOAuth(
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &NaverOAuth{
		client:      &http.Client{},
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
		jwksURL:     config.JWKsURL,
		issuer:      config.Issuer,
	}
}

func NewNaverOAuthWithClient(
	client *http.Client,
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &NaverOAuth{
		client:      client,
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
		jwksURL:     config.JWKsURL,
		issuer:      config.Issuer,
	}
}

type NaverTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   string `json:"expires_in"`
}

type NaverUserInfoResponse struct {
	ResultCode string `json:"resultcode"`
	Message    string `json:"message"`
	Response   struct {
		ID       string `json:"id"`
		Email    string `json:"email"`
		Nickname string `json:"nickname"`
		Name     string `json:"name"`
		Gender   string `json:"gender"`
		Age      string `json:"age"`
		Birthday string `json:"birthday"`
		Mobile   string `json:"mobile"`
	} `json:"response"`
}

func (n *NaverOAuth) GetAccessToken(ctx context.Context, code string, clientID string, clientSecret []byte, redirectURI string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("client_secret", string(clientSecret))
	data.Set("code", code)
	data.Set("state", "STATE_STRING") // Naver requires state for token request

	req, err := http.NewRequestWithContext(ctx, "POST", n.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("creating token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := n.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("making token request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed with status: %d", resp.StatusCode)
	}

	var tokenResp NaverTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decoding token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

func (n *NaverOAuth) GetUserInfo(ctx context.Context, accessToken string) (*out.OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", n.userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating user info request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := n.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making user info request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status: %d", resp.StatusCode)
	}

	var naverResp NaverUserInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&naverResp); err != nil {
		return nil, fmt.Errorf("decoding user info response: %w", err)
	}

	if naverResp.ResultCode != "00" {
		return nil, fmt.Errorf("naver API error: %s", naverResp.Message)
	}

	rawData, err := json.Marshal(naverResp.Response)
	if err != nil {
		return nil, fmt.Errorf("marshaling raw data: %w", err)
	}

	return &out.OAuthUserInfo{
		ProviderID: naverResp.Response.ID,
		Email:      naverResp.Response.Email,
		Nickname:   naverResp.Response.Nickname,
		RawData:    rawData,
	}, nil
}

func (n *NaverOAuth) GetAuthURL(ctx context.Context, clientID string, scopes []string, redirectURI string, state string) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)

	return n.authURL + "?" + params.Encode()
}

func (n *NaverOAuth) VerifyIDToken(ctx context.Context, idToken string, clientID string) (*out.OAuthUserInfo, error) {
	// Note: Naver may not fully support OpenID Connect with JWKS
	// If jwksURL is empty, return error
	if n.jwksURL == "" {
		return nil, fmt.Errorf("Naver does not support OpenID Connect ID token verification")
	}

	// Fetch JWKS (JSON Web Key Set) from Naver
	keySet, err := jwk.Fetch(ctx, n.jwksURL, jwk.WithHTTPClient(n.client))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	// Parse and verify the ID token
	token, err := jwt.Parse(
		[]byte(idToken),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer(n.issuer),
		jwt.WithAudience(clientID),
		jwt.WithAcceptableSkew(time.Minute),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to verify ID token: %w", err)
	}

	// Extract claims
	claims := token.PrivateClaims()

	sub := token.Subject()
	if sub == "" {
		return nil, fmt.Errorf("missing 'sub' claim in ID token")
	}

	email, _ := claims["email"].(string)
	nickname, _ := claims["nickname"].(string)

	if email == "" {
		return nil, fmt.Errorf("missing 'email' claim in ID token")
	}

	if nickname == "" {
		nickname = email
	}

	// Marshal all claims as raw data
	rawData, err := json.Marshal(claims)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal claims: %w", err)
	}

	return &out.OAuthUserInfo{
		ProviderID: sub,
		Email:      email,
		Nickname:   nickname,
		RawData:    rawData,
	}, nil
}
