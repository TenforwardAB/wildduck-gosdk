package wildduck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// M is a convenient JSON/query map for WildDuck request and response payloads.
type M map[string]any

// Client is the root WildDuck API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	Authentication *AuthenticationService
	Users          *UsersService
	Addresses      *AddressesService
	Mailboxes      *MailboxesService
	Messages       *MessagesService
	Submission     *SubmissionService
	Filters        *FiltersService
	Autoreplies    *AutorepliesService
}

// Option customizes a Client.
type Option func(*Client)

// WithHTTPClient sets the HTTP client used for API requests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// New creates a WildDuck API client using X-Access-Token authentication.
func New(apiKey, baseURL string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}

	c.Authentication = &AuthenticationService{client: c}
	c.Users = &UsersService{client: c}
	c.Addresses = &AddressesService{client: c}
	c.Mailboxes = &MailboxesService{client: c}
	c.Messages = &MessagesService{client: c}
	c.Submission = &SubmissionService{client: c}
	c.Filters = &FiltersService{client: c}
	c.Autoreplies = &AutorepliesService{client: c}

	return c
}

// APIError describes a non-2xx WildDuck response.
type APIError struct {
	StatusCode int
	Body       []byte
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Code != "" || e.Message != "" {
		return strings.TrimSpace(fmt.Sprintf("wildduck: http %d: %s %s", e.StatusCode, e.Code, e.Message))
	}
	return fmt.Sprintf("wildduck: http %d: %s", e.StatusCode, strings.TrimSpace(string(e.Body)))
}

func (c *Client) get(ctx context.Context, endpoint string, query M, out any) error {
	return c.doJSON(ctx, http.MethodGet, endpoint, query, nil, out)
}

func (c *Client) post(ctx context.Context, endpoint string, body any, out any) error {
	return c.doJSON(ctx, http.MethodPost, endpoint, nil, body, out)
}

func (c *Client) put(ctx context.Context, endpoint string, body any, out any) error {
	return c.doJSON(ctx, http.MethodPut, endpoint, nil, body, out)
}

func (c *Client) delete(ctx context.Context, endpoint string, query M, out any) error {
	return c.doJSON(ctx, http.MethodDelete, endpoint, query, nil, out)
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, query M, body any, out any) error {
	data, err := c.do(ctx, method, endpoint, query, body)
	if err != nil {
		return err
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func (c *Client) doBytes(ctx context.Context, method, endpoint string, query M, body any) ([]byte, error) {
	return c.do(ctx, method, endpoint, query, body)
}

func (c *Client) doStream(ctx context.Context, method, endpoint string, query M, body any) (io.ReadCloser, error) {
	resp, err := c.doRequest(ctx, method, endpoint, query, body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.Body, nil
	}

	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return nil, newAPIError(resp.StatusCode, data)
}

func (c *Client) do(ctx context.Context, method, endpoint string, query M, body any) ([]byte, error) {
	resp, err := c.doRequest(ctx, method, endpoint, query, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, newAPIError(resp.StatusCode, data)
	}
	return data, nil
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, query M, body any) (*http.Response, error) {
	u, err := c.url(endpoint, query)
	if err != nil {
		return nil, err
	}

	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		requestBody = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Access-Token", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.httpClient.Do(req)
}

func (c *Client) url(endpoint string, query M) (string, error) {
	u, err := url.Parse(c.baseURL + endpoint)
	if err != nil {
		return "", err
	}
	values := u.Query()
	for key, value := range query {
		if value == nil {
			continue
		}
		values.Set(key, queryValue(value))
	}
	u.RawQuery = values.Encode()
	return u.String(), nil
}

func queryValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

func pathEscape(value string) string {
	return url.PathEscape(value)
}

func newAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: statusCode, Body: body}

	var payload struct {
		Code    string `json:"code"`
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		apiErr.Code = payload.Code
		if apiErr.Code == "" {
			apiErr.Code = payload.Error
		}
		apiErr.Message = payload.Message
		if apiErr.Message == "" && payload.Error != "" && payload.Error != apiErr.Code {
			apiErr.Message = payload.Error
		}
	}

	return apiErr
}
