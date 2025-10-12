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

type GoogleOAuth struct {
	client      *http.Client
	tokenURL    string
	userInfoURL string
	authURL     string
	jwksURL     string
	issuer      string
}

func NewGoogleOAuth(
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &GoogleOAuth{
		client:      &http.Client{},
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
		jwksURL:     config.JWKsURL,
		issuer:      config.Issuer,
	}
}

func NewGoogleOAuthWithClient(
	client *http.Client,
	config configs.OAuthConfig,
) out.OAuthProvider {
	return &GoogleOAuth{
		client:      client,
		tokenURL:    config.TokenURL,
		userInfoURL: config.UserInfoURL,
		authURL:     config.AuthURL,
		jwksURL:     config.JWKsURL,
		issuer:      config.Issuer,
	}
}

type GoogleTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

func (g *GoogleOAuth) GetAccessToken(ctx context.Context, code string, clientID string, clientSecret []byte, redirectURI string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("client_id", clientID)
	data.Set("client_secret", string(clientSecret))
	data.Set("redirect_uri", redirectURI)

	req, err := http.NewRequestWithContext(ctx, "POST", g.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("creating token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := g.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("making token request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed with status: %d", resp.StatusCode)
	}

	var tokenResp GoogleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decoding token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

func (g *GoogleOAuth) GetUserInfo(ctx context.Context, accessToken string) (*out.OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", g.userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating user info request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making user info request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status: %d", resp.StatusCode)
	}

	var googleUser GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		return nil, fmt.Errorf("decoding user info response: %w", err)
	}

	rawData, err := json.Marshal(googleUser)
	if err != nil {
		return nil, fmt.Errorf("marshaling raw data: %w", err)
	}

	return &out.OAuthUserInfo{
		ProviderID: googleUser.ID,
		Email:      googleUser.Email,
		Nickname:   googleUser.Name,
		RawData:    rawData,
	}, nil
}

func (g *GoogleOAuth) GetAuthURL(ctx context.Context, clientID string, scopes []string, redirectURI string, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(scopes, " "))
	params.Set("state", state)

	return g.authURL + "?" + params.Encode()
}

func (g *GoogleOAuth) VerifyIDToken(ctx context.Context, idToken string, clientID string) (*out.OAuthUserInfo, error) {
	// Fetch JWKS (JSON Web Key Set) from Google
	keySet, err := jwk.Fetch(ctx, g.jwksURL, jwk.WithHTTPClient(g.client))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	// Parse and verify the ID token
	token, err := jwt.Parse(
		[]byte(idToken),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer(g.issuer),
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
	if email == "" {
		return nil, fmt.Errorf("missing 'email' claim in ID token")
	}

	name, _ := claims["name"].(string)
	if name == "" {
		// Fallback to email if name is not provided
		name = email
	}

	// Marshal all claims as raw data
	rawData, err := json.Marshal(claims)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal claims: %w", err)
	}

	return &out.OAuthUserInfo{
		ProviderID: sub,
		Email:      email,
		Nickname:   name,
		RawData:    rawData,
	}, nil
}
