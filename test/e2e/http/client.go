package http

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"
)

// Client wraps http.Client with builder pattern
type Client struct {
	client         *http.Client
	baseURL        string
	defaultHeaders map[string]string
}

// NewClient creates a new HTTP client
func NewClient(baseURL string) *Client {
	return &Client{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return nil
			},
		},
		baseURL:        baseURL,
		defaultHeaders: make(map[string]string),
	}
}

// NewTestClient creates a test client for httptest.Server
func NewTestClient(server *httptest.Server) *Client {
	return &Client{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL:        server.URL,
		defaultHeaders: make(map[string]string),
	}
}

// NewRequest creates a new RequestBuilder
func (c *Client) NewRequest(method, path string) *RequestBuilder {
	rb := &RequestBuilder{
		client:      c.client,
		method:      method,
		baseURL:     c.baseURL,
		path:        path,
		headers:     make(map[string]string),
		queryParams: make(map[string]string),
	}
	// Copy default headers
	for k, v := range c.defaultHeaders {
		rb.headers[k] = v
	}
	return rb
}

// Get creates a GET request builder
func (c *Client) Get(path string) *RequestBuilder {
	return c.NewRequest("GET", path)
}

// Post creates a POST request builder with JSON body
func (c *Client) Post(path string, body any) *RequestBuilder {
	return c.NewRequest("POST", path).WithBody(body)
}

// Put creates a PUT request builder with JSON body
func (c *Client) Put(path string, body any) *RequestBuilder {
	return c.NewRequest("PUT", path).WithBody(body)
}

// Delete creates a DELETE request builder
func (c *Client) Delete(path string) *RequestBuilder {
	return c.NewRequest("DELETE", path)
}

// SetDefaultHeader sets a default header that will be included in all requests
func (c *Client) SetDefaultHeader(key, value string) *Client {
	c.defaultHeaders[key] = value
	return c
}

// RemoveDefaultHeader removes a default header
func (c *Client) RemoveDefaultHeader(key string) *Client {
	delete(c.defaultHeaders, key)
	return c
}

// GetDefaultHeaders returns a copy of the default headers
func (c *Client) GetDefaultHeaders() map[string]string {
	result := make(map[string]string, len(c.defaultHeaders))
	for k, v := range c.defaultHeaders {
		result[k] = v
	}
	return result
}

// DecodeJSON reads and decodes JSON response body
func DecodeJSON(resp *http.Response, v any) error {
	defer func() { _ = resp.Body.Close() }()
	return json.NewDecoder(resp.Body).Decode(v)
}

// RequestBuilder builds HTTP requests using fluent API
type RequestBuilder struct {
	client      *http.Client
	method      string
	baseURL     string
	path        string
	body        io.Reader
	headers     map[string]string
	queryParams map[string]string
}

// WithQuery adds a query parameter
func (rb *RequestBuilder) WithQuery(key, value string) *RequestBuilder {
	rb.queryParams[key] = value
	return rb
}

// WithQueries adds multiple query parameters
func (rb *RequestBuilder) WithQueries(params map[string]string) *RequestBuilder {
	maps.Copy(rb.queryParams, params)
	return rb
}

// WithHeader adds a header
func (rb *RequestBuilder) WithHeader(key, value string) *RequestBuilder {
	rb.headers[key] = value
	return rb
}

// WithHeaders adds multiple headers
func (rb *RequestBuilder) WithHeaders(headers map[string]string) *RequestBuilder {
	maps.Copy(rb.headers, headers)
	return rb
}

// WithBody sets the request body (JSON)
func (rb *RequestBuilder) WithBody(body any) *RequestBuilder {
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return rb
		}
		rb.body = bytes.NewReader(jsonData)
	}
	return rb
}

// Do executes the HTTP request
func (rb *RequestBuilder) Do() (*http.Response, error) {
	// Build URL with query parameters
	fullURL := rb.baseURL + rb.path
	if len(rb.queryParams) > 0 {
		urlObj, err := url.Parse(fullURL)
		if err != nil {
			return nil, err
		}
		query := urlObj.Query()
		for k, v := range rb.queryParams {
			query.Set(k, v)
		}
		urlObj.RawQuery = query.Encode()
		fullURL = urlObj.String()
	}

	// Create request
	req, err := http.NewRequest(rb.method, fullURL, rb.body)
	if err != nil {
		return nil, err
	}

	// Set headers
	if rb.body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range rb.headers {
		req.Header.Set(k, v)
	}

	return rb.client.Do(req)
}
