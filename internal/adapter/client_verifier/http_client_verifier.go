package clientverifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type HTTPClientVerifier struct {
	baseURL    string
	httpClient *http.Client
}

type verifyRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type verifyResponse struct {
	ServiceID string `json:"service_id"`
}

func NewHTTPClientVerifier(baseURL string) out.ClientVerifier {
	return &HTTPClientVerifier{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (v *HTTPClientVerifier) VerifyClient(ctx context.Context, clientID sharedval.SSAMClientID, clientSecret []byte) (*out.VerifyClientResult, error) {
	req := verifyRequest{
		ClientID:     clientID.String(),
		ClientSecret: string(clientSecret),
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", v.baseURL+"/verify-client", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := v.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("client verification failed with status: %d", resp.StatusCode)
	}

	var verifyResp verifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	serviceID := sharedval.NewServiceID(verifyResp.ServiceID)

	return &out.VerifyClientResult{
		ServiceID: serviceID,
	}, nil
}
