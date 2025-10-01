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
	baseURL    string
	httpClient *http.Client
}

type verifyResponse struct {
	ServiceID string `json:"service_id"`
}

func NewHTTPClientVerifier(baseURL string) (*HTTPClientVerifier, error) {
	verifier := &HTTPClientVerifier{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}

	// Perform health check
	if err := verifier.healthCheck(context.Background()); err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}

	return verifier, nil
}

func (v *HTTPClientVerifier) healthCheck(ctx context.Context) error {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", v.baseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := v.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send health check request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status: %d", resp.StatusCode)
	}

	return nil
}

func (v *HTTPClientVerifier) VerifyClient(ctx context.Context, clientID string, clientSecret []byte) (*out.VerifyClientResult, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", v.baseURL+"/client-access/verify", bytes.NewBuffer(nil))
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
