package astroim

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config configures an AstroTalk Server OpenAPI Client.
type Config struct {
	// BaseURL is the OpenAPI Gateway origin (defaults to ASTRO_API_BASE).
	BaseURL string
	// AppKey is the public tenant application key (defaults to ASTRO_APP_KEY).
	AppKey string
	// ServerSecret is the HMAC-SHA256 signing secret (defaults to ASTRO_SERVER_SECRET).
	ServerSecret string
	// Timeout is the per-request HTTP timeout (defaults to 10s).
	Timeout time.Duration
	// MaxRetriesOn429 controls automatic HTTP 429 retries (0 defaults to 2; set < 0 to disable).
	MaxRetriesOn429 int
	// MaxRetryDelay caps the Retry-After sleep duration on HTTP 429 (defaults to 5s).
	MaxRetryDelay time.Duration
	// HTTPClient optionally overrides the underlying *http.Client.
	HTTPClient *http.Client
}

// Client is a thread-safe stateless Go client for AstroTalk Server OpenAPI.
type Client struct {
	baseURL         string
	appKey          string
	serverSecret    string
	maxRetriesOn429 int
	maxRetryDelay   time.Duration
	httpClient      *http.Client

	Users    *UsersService
	Bans     *BansService
	Groups   *GroupsService
	Messages *MessagesService
}

// NewClient constructs a new AstroTalk Server OpenAPI Client.
func NewClient(cfg Config) (*Client, error) {
	baseURL := firstNonBlank(cfg.BaseURL, os.Getenv("ASTRO_API_BASE"))
	appKey := firstNonBlank(cfg.AppKey, os.Getenv("ASTRO_APP_KEY"))
	secret := firstNonBlank(cfg.ServerSecret, os.Getenv("ASTRO_SERVER_SECRET"))

	if baseURL == "" {
		return nil, errors.New("astroim: BaseURL (or ASTRO_API_BASE) is required")
	}
	if appKey == "" {
		return nil, errors.New("astroim: AppKey (or ASTRO_APP_KEY) is required")
	}
	if secret == "" {
		return nil, errors.New("astroim: ServerSecret (or ASTRO_SERVER_SECRET) is required")
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	maxRetries := cfg.MaxRetriesOn429
	if maxRetries == 0 {
		maxRetries = 2
	} else if maxRetries < 0 {
		maxRetries = 0
	}
	maxDelay := cfg.MaxRetryDelay
	if maxDelay <= 0 {
		maxDelay = 5 * time.Second
	}
	httpCli := cfg.HTTPClient
	if httpCli == nil {
		httpCli = &http.Client{Timeout: timeout}
	}

	c := &Client{
		baseURL:         strings.TrimRight(baseURL, "/"),
		appKey:          appKey,
		serverSecret:    secret,
		maxRetriesOn429: maxRetries,
		maxRetryDelay:   maxDelay,
		httpClient:      httpCli,
	}
	c.Users = &UsersService{c: c}
	c.Bans = &BansService{c: c}
	c.Groups = &GroupsService{c: c}
	c.Messages = &MessagesService{c: c}
	return c, nil
}

func (c *Client) BaseURL() string { return c.baseURL }
func (c *Client) AppKey() string  { return c.appKey }

func (c *Client) String() string {
	return fmt.Sprintf("AstroServerClient{BaseURL:%q, AppKey:%q, ServerSecret:\"***\"}", c.baseURL, c.appKey)
}

func (c *Client) GoString() string {
	return c.String()
}

// Healthz queries GET /healthz without authentication.
func (c *Client) Healthz(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.rawRequest(ctx, http.MethodGet, "/healthz", nil, nil, false, false, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// OpenAPISpec queries GET /v3/api-docs without authentication.
func (c *Client) OpenAPISpec(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.rawRequest(ctx, http.MethodGet, "/v3/api-docs", nil, nil, false, false, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type queryPair struct {
	key string
	val string
}

func (c *Client) request(ctx context.Context, method, path string, query []queryPair, body any, out any) error {
	return c.rawRequest(ctx, method, path, query, body, true, true, out)
}

func (c *Client) rawRequest(
	ctx context.Context,
	method string,
	path string,
	query []queryPair,
	body any,
	authenticated bool,
	unwrapEnvelope bool,
	out any,
) error {
	if ctx == nil {
		ctx = context.Background()
	}
	upperMethod := strings.ToUpper(strings.TrimSpace(method))
	rawQuery := encodeQuery(query)

	var rawBody []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("astroim: marshal request body: %w", err)
		}
		rawBody = encoded
	}

	fullURL := c.baseURL + path
	if rawQuery != "" {
		fullURL += "?" + rawQuery
	}

	attempt := 0
	for {
		var bodyReader io.Reader
		if len(rawBody) > 0 {
			bodyReader = bytes.NewReader(rawBody)
		}
		req, err := http.NewRequestWithContext(ctx, upperMethod, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("astroim: create request: %s", c.scrub(err.Error()))
		}
		req.Header.Set("Accept", "application/json")
		if len(rawBody) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}

		if authenticated {
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			nonce, err := generateNonce()
			if err != nil {
				return err
			}
			sig, err := SignRequest(c.serverSecret, upperMethod, path, rawQuery, ts, nonce, rawBody)
			if err != nil {
				return err
			}
			req.Header.Set(HeaderAppKey, c.appKey)
			req.Header.Set(HeaderTimestamp, ts)
			req.Header.Set(HeaderNonce, nonce)
			req.Header.Set(HeaderSignature, sig)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return &ApiError{
				HTTPStatus: 0,
				Code:       50401,
				ErrorCode:  "NETWORK_OR_TIMEOUT",
				Message:    fmt.Sprintf("Request %s %s failed: %s", upperMethod, path, c.scrub(err.Error())),
			}
		}

		respBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return &ApiError{
				HTTPStatus: resp.StatusCode,
				Code:       50401,
				ErrorCode:  "NETWORK_OR_TIMEOUT",
				Message:    c.scrub(readErr.Error()),
			}
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt < c.maxRetriesOn429 {
			attempt++
			delay := c.computeRetryDelay(resp.Header.Get("Retry-After"))
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}

		headerReqID := resp.Header.Get("X-Request-Id")

		if !unwrapEnvelope {
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return c.parseApiError(resp.StatusCode, respBytes, headerReqID)
			}
			if out != nil && len(respBytes) > 0 {
				if err := json.Unmarshal(respBytes, out); err != nil {
					return &ApiError{
						HTTPStatus: resp.StatusCode,
						Code:       resp.StatusCode,
						ErrorCode:  "INVALID_JSON_RESPONSE",
						Message:    c.scrub(string(respBytes)),
						RequestID:  headerReqID,
					}
				}
			}
			return nil
		}

		var env apiEnvelope
		if len(respBytes) > 0 {
			if err := json.Unmarshal(respBytes, &env); err != nil {
				return &ApiError{
					HTTPStatus: resp.StatusCode,
					Code:       resp.StatusCode,
					ErrorCode:  "INVALID_JSON_RESPONSE",
					Message:    c.scrub(string(respBytes)),
					RequestID:  headerReqID,
				}
			}
		}

		reqID := env.RequestID
		if reqID == "" {
			reqID = headerReqID
		}
		bizCode := resp.StatusCode
		if env.Code != nil {
			bizCode = *env.Code
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 || (env.Code != nil && *env.Code != 0) {
			msg := env.Message
			if msg == "" {
				msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
			return &ApiError{
				HTTPStatus: resp.StatusCode,
				Code:       bizCode,
				ErrorCode:  env.ErrorCode,
				Message:    c.scrub(msg),
				RequestID:  reqID,
			}
		}

		if out != nil && len(env.Data) > 0 && string(env.Data) != "null" {
			if err := json.Unmarshal(env.Data, out); err != nil {
				return &ApiError{
					HTTPStatus: resp.StatusCode,
					Code:       resp.StatusCode,
					ErrorCode:  "INVALID_JSON_DATA",
					Message:    c.scrub(err.Error()),
					RequestID:  reqID,
				}
			}
		}
		return nil
	}
}

func (c *Client) parseApiError(status int, respBytes []byte, headerReqID string) error {
	var env apiEnvelope
	if len(respBytes) > 0 && json.Unmarshal(respBytes, &env) == nil {
		code := status
		if env.Code != nil {
			code = *env.Code
		}
		reqID := env.RequestID
		if reqID == "" {
			reqID = headerReqID
		}
		msg := env.Message
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", status)
		}
		return &ApiError{
			HTTPStatus: status,
			Code:       code,
			ErrorCode:  env.ErrorCode,
			Message:    c.scrub(msg),
			RequestID:  reqID,
		}
	}
	return &ApiError{
		HTTPStatus: status,
		Code:       status,
		ErrorCode:  "HTTP_ERROR",
		Message:    c.scrub(string(respBytes)),
		RequestID:  headerReqID,
	}
}

func (c *Client) computeRetryDelay(headerVal string) time.Duration {
	secs := 1.0
	if trimmed := strings.TrimSpace(headerVal); trimmed != "" {
		if parsed, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsNaN(parsed) && parsed >= 0 {
			secs = parsed
		}
	}
	delay := time.Duration(secs * float64(time.Second))
	if delay < 50*time.Millisecond {
		delay = 50 * time.Millisecond
	}
	if delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	return delay
}

func (c *Client) scrub(text string) string {
	if len(c.serverSecret) >= 4 && strings.Contains(text, c.serverSecret) {
		return strings.ReplaceAll(text, c.serverSecret, "[REDACTED]")
	}
	return text
}

func generateNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("astroim: generate nonce: %w", err)
	}
	return "sdk-" + hex.EncodeToString(b[:]), nil
}

func encodeSegment(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func encodeQuery(pairs []queryPair) string {
	if len(pairs) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, p := range pairs {
		if p.val == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(encodeSegment(p.key))
		sb.WriteByte('=')
		sb.WriteString(encodeSegment(p.val))
	}
	return sb.String()
}

func firstNonBlank(primary, fallback string) string {
	if t := strings.TrimSpace(primary); t != "" {
		return t
	}
	return strings.TrimSpace(fallback)
}
