package ampost

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math"
	mathrand "math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DefaultBaseURL is the Ampost API.
const DefaultBaseURL = "https://api.ampost.io"

// Client calls the Ampost API. Create one with [NewClient]; it is safe for concurrent use.
type Client struct {
	// Platforms reads each platform's rules: text length, media, first comments, threads and options.
	Platforms *PlatformsService
	// Accounts lists, connects and disconnects social accounts.
	Accounts *AccountsService
	// Posts creates, validates, publishes, schedules and manages posts.
	Posts *PostsService
	// Media uploads images and videos for posts.
	Media *MediaService
	// Workspace reads the workspace the API key acts in.
	Workspace *WorkspaceService
	// Webhooks manages webhooks that send post and account events to your URL.
	Webhooks *WebhooksService

	apiKey        string
	baseURL       string
	httpClient    *http.Client
	userAgent     string
	maxRetries    int
	maxRetryDelay time.Duration
	sleep         func(context.Context, time.Duration) error
}

// Option configures a [Client].
type Option func(*Client)

// WithBaseURL sets the API's base URL. Default: AMPOST_BASE_URL, else https://api.ampost.io.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient sets the HTTP client, for a custom timeout, transport, proxy or instrumentation.
// Default: an http.Client with a 60 second timeout.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithMaxRetries sets how many times a call is retried after a 429, a 5xx or a network error.
// Default: 2. See the package docs for which calls are retried.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// WithMaxRetryDelay sets the longest Retry-After the client waits for; a longer one returns the
// error instead. Default: 60 seconds.
func WithMaxRetryDelay(d time.Duration) Option {
	return func(c *Client) { c.maxRetryDelay = d }
}

// WithUserAgent adds a product token in front of the SDK's User-Agent, for example "my-app/1.2".
func WithUserAgent(product string) Option {
	return func(c *Client) { c.userAgent = product + " " + c.userAgent }
}

// NewClient returns a client that authenticates with apiKey, an Ampost API key from
// https://ampost.io/app/settings/api-keys. An empty apiKey falls back to AMPOST_API_KEY.
func NewClient(apiKey string, opts ...Option) *Client {
	if strings.TrimSpace(apiKey) == "" {
		apiKey = strings.TrimSpace(os.Getenv("AMPOST_API_KEY"))
	}
	baseURL := strings.TrimSpace(os.Getenv("AMPOST_BASE_URL"))
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	c := &Client{
		apiKey:        apiKey,
		baseURL:       strings.TrimRight(baseURL, "/"),
		httpClient:    &http.Client{Timeout: 60 * time.Second},
		userAgent:     "ampost-go/" + Version,
		maxRetries:    2,
		maxRetryDelay: 60 * time.Second,
		sleep:         sleepContext,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Platforms = &PlatformsService{client: c}
	c.Accounts = &AccountsService{client: c}
	c.Posts = &PostsService{client: c}
	c.Media = &MediaService{client: c}
	c.Workspace = &WorkspaceService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	return c
}

// String never shows the API key.
func (c *Client) String() string {
	return fmt.Sprintf("ampost.Client{baseURL: %q}", c.baseURL)
}

// RequestOption changes one call.
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
	header         http.Header
	maxRetries     *int
}

// WithIdempotencyKey sets the Idempotency-Key of a call that takes one (Posts.Create, Posts.Publish,
// Posts.Retry, Accounts.Connect, Webhooks.Create). The same key with the same request returns the first
// result for 24 hours, so a job that restarts never posts twice. Without it the SDK sends a new random
// key per call, kept across that call's retries. Other calls ignore it.
func WithIdempotencyKey(key string) RequestOption {
	return func(rc *requestConfig) { rc.idempotencyKey = key }
}

// WithHeader adds a header to one call.
func WithHeader(name, value string) RequestOption {
	return func(rc *requestConfig) {
		if rc.header == nil {
			rc.header = http.Header{}
		}
		rc.header.Add(name, value)
	}
}

// WithRetries sets the number of retries for one call.
func WithRetries(n int) RequestOption {
	return func(rc *requestConfig) { rc.maxRetries = &n }
}

// operation is one API call.
type operation struct {
	method     string
	path       string // already escaped
	query      url.Values
	body       any // sent as JSON when not nil
	idempotent bool
}

// do sends op with auth, the idempotency key and retries, and decodes the JSON answer into out.
func (c *Client) do(ctx context.Context, op operation, out any, opts []RequestOption) error {
	if c.apiKey == "" {
		return ErrMissingAPIKey
	}
	var rc requestConfig
	for _, opt := range opts {
		opt(&rc)
	}
	var payload []byte
	if op.body != nil {
		var err error
		if payload, err = json.Marshal(op.body); err != nil {
			return fmt.Errorf("ampost: encode request: %w", err)
		}
	}
	idempotencyKey := ""
	if op.idempotent {
		idempotencyKey = rc.idempotencyKey
		if idempotencyKey == "" {
			idempotencyKey = newUUID()
		}
	}
	endpoint := c.baseURL + op.path
	if len(op.query) > 0 {
		endpoint += "?" + op.query.Encode()
	}
	maxRetries := c.maxRetries
	if rc.maxRetries != nil {
		maxRetries = *rc.maxRetries
	}
	// Without a key, a write that timed out may have been done: only reads and keyed writes repeat.
	repeatable := op.method == http.MethodGet || op.idempotent

	for attempt := 0; ; attempt++ {
		var body io.Reader
		if payload != nil {
			body = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, op.method, endpoint, body)
		if err != nil {
			return fmt.Errorf("ampost: %w", err)
		}
		for name, values := range rc.header {
			for _, value := range values {
				req.Header.Add(name, value)
			}
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil || !repeatable || attempt >= maxRetries {
				return fmt.Errorf("ampost: %s %s: %w", op.method, op.path, err)
			}
			if err := c.sleep(ctx, backoff(attempt)); err != nil {
				return err
			}
			continue
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			if ctx.Err() != nil || !repeatable || attempt >= maxRetries {
				return fmt.Errorf("ampost: read response: %w", err)
			}
			if err := c.sleep(ctx, backoff(attempt)); err != nil {
				return err
			}
			continue
		}
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			if out == nil || len(bytes.TrimSpace(data)) == 0 {
				return nil
			}
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("ampost: decode response: %w (body: %s)", err, truncate(string(data), 200))
			}
			return nil
		}

		apiErr := newAPIError(res, data)
		delay, retry := c.retryDelay(apiErr, attempt, repeatable)
		if !retry || attempt >= maxRetries {
			return apiErr
		}
		if err := c.sleep(ctx, delay); err != nil {
			return err
		}
	}
}

// retryDelay says whether to retry an error answer, and after how long.
func (c *Client) retryDelay(e *APIError, attempt int, repeatable bool) (time.Duration, bool) {
	retryable := e.StatusCode == http.StatusTooManyRequests || // refused before anything ran
		e.Code == "IDEMPOTENCY_REQUEST_IN_PROGRESS" || // the first request with this key still runs
		((e.StatusCode >= 500 || e.StatusCode == http.StatusRequestTimeout) && repeatable)
	if !retryable {
		return 0, false
	}
	wait, ok := e.RetryAfter()
	if !ok {
		return backoff(attempt), true
	}
	// A quota reset days away is not worth blocking on.
	return wait, wait <= c.maxRetryDelay
}

// backoff is exponential with jitter: about 0.5 s, 1 s, 2 s, ... up to 8 s.
func backoff(attempt int) time.Duration {
	base := math.Min(0.5*math.Pow(2, float64(attempt)), 8)
	return time.Duration(base * (0.75 + mathrand.Float64()*0.5) * float64(time.Second))
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// newUUID returns a random (version 4) UUID.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("ampost: crypto/rand: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// ListParams pages through a list: Limit items (the API's default when 0) from Offset. Each list
// answer's Pagination says whether more items follow (HasMore).
type ListParams struct {
	Limit  int
	Offset int
}

func (p *ListParams) values() url.Values {
	q := url.Values{}
	if p != nil {
		setPage(q, p.Limit, p.Offset)
	}
	return q
}

// String returns a pointer to s, for optional request fields.
func String(s string) *string { return &s }

// Bool returns a pointer to b, for optional request fields.
func Bool(b bool) *bool { return &b }
