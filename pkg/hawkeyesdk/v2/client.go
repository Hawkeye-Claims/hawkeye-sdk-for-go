// Package hawkeye provides the opt-in Hawkeye v2 API client.
package hawkeye

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Environment string

const (
	Production Environment = "production"
	QA         Environment = "qa"
	Local      Environment = "local"
)

type config struct {
	environment Environment
	baseURL     string
	httpClient  *http.Client
	admin       bool
}

// Option configures a client only during construction.
type Option func(*config) error

func WithAdminAccess(admin bool) Option {
	return func(c *config) error { c.admin = admin; return nil }
}

func WithEnvironment(env Environment) Option {
	return func(c *config) error {
		switch env {
		case Production, QA, Local:
			c.environment = env
			return nil
		default:
			return fmt.Errorf("%w: unknown environment %q", ErrInvalidInput, env)
		}
	}
}

// WithBaseURL accepts an API root, without /client or /admin.
// It cannot be combined with WithEnvironment.
func WithBaseURL(baseURL string) Option {
	return func(c *config) error {
		c.baseURL = baseURL
		if baseURL == "" {
			return fmt.Errorf("%w: empty base URL", ErrInvalidInput)
		}
		return nil
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *config) error {
		if client == nil {
			return fmt.Errorf("%w: nil HTTP client", ErrInvalidInput)
		}
		c.httpClient = client
		return nil
	}
}

// Client holds immutable connection settings. Services share those settings.
type Client struct {
	token              string
	baseURL            string
	httpClient         *http.Client
	Users              *UsersService
	Financials         *FinancialsService
	Entities           *EntitiesService
	Claims             *ClaimsService
	InsuranceCompanies *InsuranceCompaniesService
	Documents          *DocumentsService
	LogTrails          *LogTrailsService
	Invoices           *InvoicesService
}

func New(token string, options ...Option) (*Client, error) {
	if strings.TrimSpace(token) == "" || strings.ContainsAny(token, "\r\n") {
		return nil, fmt.Errorf("%w: invalid token", ErrInvalidInput)
	}
	cfg := config{httpClient: &http.Client{Timeout: 30 * time.Second}}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil option", ErrInvalidInput)
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.baseURL != "" && cfg.environment != "" {
		return nil, fmt.Errorf("%w: base URL and environment are mutually exclusive", ErrInvalidInput)
	}
	if cfg.baseURL == "" {
		switch cfg.environment {
		case QA:
			cfg.baseURL = "https://qa.hawkeye.g2it.co/api/v2"
		case Local:
			cfg.baseURL = "http://localhost:3000/api/v2"
		default:
			cfg.baseURL = "https://hawkeye.g2it.co/api/v2"
		}
	}
	u, err := url.Parse(cfg.baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, fmt.Errorf("%w: invalid base URL", ErrInvalidInput)
	}
	path := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(path, "/client") || strings.HasSuffix(path, "/admin") {
		return nil, fmt.Errorf("%w: base URL must not contain an access prefix", ErrInvalidInput)
	}
	baseURL := strings.TrimRight(u.String(), "/")
	// Copy the HTTP client so later changes to its timeout or transport do not
	// change this client's construction settings. The transport itself is shared.
	httpClient := *cfg.httpClient
	client := &Client{token: token, baseURL: baseURL + "/client", httpClient: &httpClient}
	if cfg.admin {
		client.baseURL = baseURL + "/admin"
	}
	client.Users = &UsersService{client: client}
	client.Financials = &FinancialsService{client: client}
	client.Entities = &EntitiesService{client: client}
	client.Claims = &ClaimsService{client: client}
	client.InsuranceCompanies = &InsuranceCompaniesService{client: client}
	client.Documents = &DocumentsService{client: client}
	client.LogTrails = &LogTrailsService{client: client}
	client.Invoices = &InvoicesService{client: client}
	return client, nil
}

func (c *Client) get(ctx context.Context, path string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	return c.do(req, result)
}

// post sends a write once. It never retries a failed or ambiguous submission.
func (c *Client) post(ctx context.Context, path string, body, result any, userID *UserID) error {
	if userID != nil && *userID <= 0 {
		return fmt.Errorf("%w: user ID must be positive", ErrInvalidInput)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("hawkeye: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if userID != nil {
		req.Header.Set("X-Hawk-User-ID", fmt.Sprint(*userID))
	}
	return c.do(req, result)
}

func (c *Client) do(req *http.Request, result any) error {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	httpClient := c.httpClient
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		// A redirect can replay a write. Keep this policy local to the request
		// so reads retain the configured redirect behavior.
		writeClient := *httpClient
		writeClient.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		httpClient = &writeClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		// Non-JSON failures still retain their HTTP classification.
		_ = json.NewDecoder(resp.Body).Decode(apiErr)
		apiErr.StatusCode = resp.StatusCode
		return apiErr
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("hawkeye: decode response: %w", err)
	}
	return nil
}
