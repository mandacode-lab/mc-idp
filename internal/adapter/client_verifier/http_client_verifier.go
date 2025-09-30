package clientverifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type HTTPClientVerifier struct {
	authURL    string
	httpClient *http.Client
}

type verifyResponse struct {
	ServiceID string `json:"service_id"`
}

func NewHTTPClientVerifier(authURL string) out.ClientVerifier {
	return &HTTPClientVerifier{
		authURL:    authURL,
		httpClient: &http.Client{},
	}
}

func (v *HTTPClientVerifier) VerifyClient(ctx context.Context, clientID string, clientSecret []byte) (*out.VerifyClientResult, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", v.authURL, bytes.NewBuffer(nil))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.SetBasicAuth(clientID, string(clientSecret))

	resp, err := v.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("client verification failed with status: %d", resp.StatusCode)
	}

	var verifyResp verifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &out.VerifyClientResult{
		ServiceID: verifyResp.ServiceID,
	}, nil
}
