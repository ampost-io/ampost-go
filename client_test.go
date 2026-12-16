package ampost

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// recorded is one request the fake API received.
type recorded struct {
	Method string
	Path   string
	Query  string
	Header http.Header
	Body   string
}

// fakeAPI answers each request with the next reply of its route ("METHOD /path"); a route with no
// replies left answers 200 {}.
type fakeAPI struct {
	t        *testing.T
	mu       sync.Mutex
	requests []recorded
	replies  map[string][]reply
	server   *httptest.Server
}

type reply struct {
	status int
	header map[string]string
	body   string
}

func newFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	f := &fakeAPI{t: t, replies: map[string][]reply{}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.requests = append(f.requests, recorded{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), string(body)})
		key := r.Method + " " + r.URL.EscapedPath()
		rep := reply{status: http.StatusOK, body: "{}"}
		if queue := f.replies[key]; len(queue) > 0 {
			rep, f.replies[key] = queue[0], queue[1:]
		}
		f.mu.Unlock()
		for name, value := range rep.header {
			w.Header().Set(name, value)
		}
		if rep.status == 0 {
			rep.status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		io.WriteString(w, rep.body)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAPI) on(route string, replies ...reply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[route] = append(f.replies[route], replies...)
}

func (f *fakeAPI) client(opts ...Option) *Client {
	c := NewClient("amp_test_key", append([]Option{WithBaseURL(f.server.URL)}, opts...)...)
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return c
}

func (f *fakeAPI) last() recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) == 0 {
		f.t.Fatal("no request was sent")
	}
	return f.requests[len(f.requests)-1]
}

func (f *fakeAPI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

const postJSON = `{
  "id": "4f1c6d2e-0000-4000-8000-000000000001",
  "status": "published",
  "targets": [{"platformSetId": null, "platforms": ["bluesky"]}],
  "platforms": ["bluesky"],
  "text": "Hello",
  "firstComment": null,
  "linkUrl": null,
  "media": [],
  "mediaFit": "pad",
  "thread": [],
  "options": {"tiktok": {"privacyLevel": "SELF_ONLY", "consent": true}},
  "scheduledFor": "2026-12-20T09:00:00Z",
  "queuePlatformSetId": null,
  "source": "api",
  "createdBy": "user_1",
  "metadata": null,
  "platformPosts": [{
    "platform": "bluesky", "accountId": "acc_1", "platformSetId": null, "status": "published",
    "platformPostId": "at://x", "publishedUrl": "https://bsky.app/profile/x/post/1", "text": null,
    "error": null, "notice": null, "warnings": [], "attempts": 1, "nextAttemptAt": null,
    "firstComment": null, "mediaTransforms": null, "thread": null,
    "createdAt": "2026-12-16T10:00:00Z", "updatedAt": "2026-12-16T10:00:01Z"
  }],
  "createdAt": "2026-12-16T10:00:00Z",
  "updatedAt": "2026-12-16T10:00:01Z"
}`

func TestAuthUserAgentAndJSONBody(t *testing.T) {
	f := newFakeAPI(t)
	f.on("POST /api/posts", reply{status: 201, body: postJSON})
	post, err := f.client().Posts.Create(context.Background(), &CreatePostRequest{
		Text:       "Hello",
		Targets:    []PostTargetInput{{Platforms: []string{"bluesky"}}},
		PublishNow: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := f.last()
	if got := req.Header.Get("Authorization"); got != "Bearer amp_test_key" {
		t.Errorf("Authorization = %q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "ampost-go/"+Version {
		t.Errorf("User-Agent = %q", got)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		t.Fatal(err)
	}
	want := `{"publishNow":true,"targets":[{"platforms":["bluesky"]}],"text":"Hello"}`
	if got, _ := json.Marshal(body); string(got) != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if post.ID != "4f1c6d2e-0000-4000-8000-000000000001" || post.Status != "published" {
		t.Errorf("post = %+v", post.Post)
	}
	if pp := post.PlatformPosts[0]; pp.PublishedURL == nil || *pp.PublishedURL != "https://bsky.app/profile/x/post/1" {
		t.Errorf("platformPosts[0] = %+v", pp)
	}
	if post.Options["tiktok"]["privacyLevel"] != "SELF_ONLY" {
		t.Errorf("options = %v", post.Options)
	}
	if post.ScheduledFor == nil || !post.ScheduledFor.Equal(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("scheduledFor = %v", post.ScheduledFor)
	}
}

func TestTikTokOptionsAndSchedule(t *testing.T) {
	f := newFakeAPI(t)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	_, err := f.client().Posts.Create(context.Background(), &CreatePostRequest{
		Text:         "New video",
		Targets:      []PostTargetInput{{Platforms: []string{"tiktok"}}},
		Media:        []MediaInput{{URL: "https://example.com/v.mp4", Type: "video"}},
		Options:      PostOptions{"tiktok": {"privacyLevel": "PUBLIC_TO_EVERYONE", "consent": true}},
		ScheduledFor: &at,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"targets":[{"platforms":["tiktok"]}],"text":"New video","media":[{"url":"https://example.com/v.mp4","type":"video"}],` +
		`"options":{"tiktok":{"consent":true,"privacyLevel":"PUBLIC_TO_EVERYONE"}},"scheduledFor":"2026-12-20T09:00:00Z"}`
	if got := f.last().Body; got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}
}

func TestIdempotencyKey(t *testing.T) {
	f := newFakeAPI(t)
	c := f.client()
	ctx := context.Background()

	if _, err := c.Posts.Publish(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	auto := f.last().Header.Get("Idempotency-Key")
	if len(auto) != 36 || auto[14] != '4' {
		t.Errorf("generated key %q is not a v4 UUID", auto)
	}
	if _, err := c.Posts.Publish(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	if again := f.last().Header.Get("Idempotency-Key"); again == auto {
		t.Error("each call should get a new key")
	}

	if _, err := c.Posts.Create(ctx, &CreatePostRequest{}, WithIdempotencyKey("release-v1.4.0")); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Header.Get("Idempotency-Key"); got != "release-v1.4.0" {
		t.Errorf("Idempotency-Key = %q", got)
	}

	if _, err := c.Posts.Get(ctx, "p1", WithIdempotencyKey("ignored")); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("a GET sent Idempotency-Key %q", got)
	}
}

func TestRetryKeepsIdempotencyKey(t *testing.T) {
	f := newFakeAPI(t)
	f.on("POST /api/posts",
		reply{status: 503, body: `{"error":{"code":"INTERNAL_ERROR","message":"down"}}`},
		reply{status: 429, header: map[string]string{"Retry-After": "1"}, body: `{"error":{"code":"RATE_LIMITED","message":"slow"}}`},
		reply{status: 201, body: postJSON})
	if _, err := f.client().Posts.Create(context.Background(), &CreatePostRequest{}); err != nil {
		t.Fatal(err)
	}
	if f.count() != 3 {
		t.Fatalf("sent %d requests, want 3", f.count())
	}
	keys := map[string]bool{}
	for _, r := range f.requests {
		keys[r.Header.Get("Idempotency-Key")] = true
		if r.Body != "{\"targets\":null}" {
			t.Errorf("retry body = %q", r.Body)
		}
	}
	if len(keys) != 1 {
		t.Errorf("retries used %d keys, want 1", len(keys))
	}
}

func TestNoRetryOfUnkeyedWriteOn5xx(t *testing.T) {
	f := newFakeAPI(t)
	f.on("POST /api/posts/p1/unpublish", reply{status: 502, body: `{"error":{"code":"PLATFORM_REQUEST_FAILED","message":"x"}}`})
	_, err := f.client().Posts.Unpublish(context.Background(), "p1", nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 502 {
		t.Fatalf("err = %v", err)
	}
	if f.count() != 1 {
		t.Errorf("sent %d requests, want 1", f.count())
	}
}

func TestLongRetryAfterIsNotWaited(t *testing.T) {
	f := newFakeAPI(t)
	f.on("GET /api/posts", reply{status: 429, header: map[string]string{"Retry-After": "86400"}, body: `{"error":{"code":"QUOTA_EXCEEDED","message":"monthly quota"}}`})
	_, err := f.client().Posts.List(context.Background(), nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "QUOTA_EXCEEDED" {
		t.Fatalf("err = %v", err)
	}
	if wait, ok := apiErr.RetryAfter(); !ok || wait != 24*time.Hour {
		t.Errorf("RetryAfter = %v, %v", wait, ok)
	}
	if f.count() != 1 {
		t.Errorf("sent %d requests, want 1", f.count())
	}
}

func TestMaxRetries(t *testing.T) {
	f := newFakeAPI(t)
	for i := 0; i < 5; i++ {
		f.on("GET /api/accounts", reply{status: 500, body: `{"error":{"code":"INTERNAL_ERROR","message":"x"}}`})
	}
	if _, err := f.client().Accounts.List(context.Background(), nil); err == nil {
		t.Fatal("want an error")
	}
	if f.count() != 3 {
		t.Errorf("default: sent %d requests, want 3", f.count())
	}
	if _, err := f.client(WithMaxRetries(0)).Accounts.List(context.Background(), nil); err == nil {
		t.Fatal("want an error")
	}
	if f.count() != 4 {
		t.Errorf("WithMaxRetries(0): sent %d requests in total, want 4", f.count())
	}
}

func TestErrorDecoding(t *testing.T) {
	cases := []struct {
		name, body    string
		status        int
		code, message string
		hasIssues     bool
	}{
		{"envelope", `{"error":{"code":"CONTENT_TOO_LONG","message":"Text is 400 characters; Bluesky allows 300","details":{"issues":[{"path":"text"}]}}}`, 400, "CONTENT_TOO_LONG", "Text is 400 characters; Bluesky allows 300", true},
		{"string error", `{"error":"Not allowed"}`, 403, "HTTP_403", "Not allowed", false},
		{"not JSON", `<html>Bad gateway</html>`, 502, "HTTP_502", "<html>Bad gateway</html>", false},
		{"empty", ``, 404, "HTTP_404", "Request failed", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeAPI(t)
			f.on("POST /api/posts/validate", reply{status: tc.status, header: map[string]string{"X-Request-Id": "req_123"}, body: tc.body})
			_, err := f.client().Posts.Validate(context.Background(), &CreatePostRequest{})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v (%T)", err, err)
			}
			if apiErr.StatusCode != tc.status || apiErr.Code != tc.code || apiErr.Message != tc.message || apiErr.RequestID != "req_123" {
				t.Errorf("got %+v", apiErr)
			}
			if _, ok := apiErr.Details["issues"]; ok != tc.hasIssues {
				t.Errorf("details = %v", apiErr.Details)
			}
			if want := "ampost: " + tc.message; !strings.HasPrefix(err.Error(), "ampost: ") || !strings.Contains(err.Error(), tc.code) {
				t.Errorf("Error() = %q, want it like %q", err.Error(), want)
			}
		})
	}
}

func TestMissingAPIKey(t *testing.T) {
	t.Setenv("AMPOST_API_KEY", "")
	_, err := NewClient("").Platforms.List(context.Background(), nil)
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestEnvironmentFallbacks(t *testing.T) {
	f := newFakeAPI(t)
	t.Setenv("AMPOST_API_KEY", "amp_from_env")
	t.Setenv("AMPOST_BASE_URL", f.server.URL+"/")
	if _, err := NewClient("").Workspace.Get(context.Background()); err != nil {
		t.Fatal(err)
	}
	req := f.last()
	if req.Path != "/api/workspaces/current" || req.Header.Get("Authorization") != "Bearer amp_from_env" {
		t.Errorf("got %s with %q", req.Path, req.Header.Get("Authorization"))
	}
	if s := NewClient("amp_secret").String(); strings.Contains(s, "amp_secret") {
		t.Errorf("String() shows the key: %s", s)
	}
}

func TestQueryParamsAndPathEscaping(t *testing.T) {
	f := newFakeAPI(t)
	c := f.client()
	ctx := context.Background()
	if _, err := c.Posts.List(ctx, &PostListParams{Status: "failed", Platform: "tiktok", Limit: 50, Offset: 100}); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Query; got != "limit=50&offset=100&platform=tiktok&status=failed" {
		t.Errorf("query = %q", got)
	}
	if _, err := c.Accounts.List(ctx, &AccountListParams{PlatformSetID: "set 1"}); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Query; got != "platformSetId=set+1" {
		t.Errorf("query = %q", got)
	}
	if _, err := c.Posts.Get(ctx, "../accounts"); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Path; got != "/api/posts/..%2Faccounts" {
		t.Errorf("path = %q", got)
	}
}

func TestRetryAndUnpublishBodies(t *testing.T) {
	f := newFakeAPI(t)
	c := f.client()
	ctx := context.Background()
	if _, err := c.Posts.Retry(ctx, "p1", nil); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Body; got != "{}" {
		t.Errorf("retry body = %q", got)
	}
	if _, err := c.Posts.Unpublish(ctx, "p1", []string{"a1", "a2"}); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Body; got != `{"accountIds":["a1","a2"]}` {
		t.Errorf("unpublish body = %q", got)
	}
}

func TestUpdateSendsOnlySetFields(t *testing.T) {
	f := newFakeAPI(t)
	if _, err := f.client().Posts.Update(context.Background(), "p1", &UpdatePostRequest{Text: String("")}); err != nil {
		t.Fatal(err)
	}
	if req := f.last(); req.Method != http.MethodPatch || req.Body != `{"text":""}` {
		t.Errorf("got %s %s", req.Method, req.Body)
	}
}

func TestWithHeaderAndContextCancel(t *testing.T) {
	f := newFakeAPI(t)
	c := f.client()
	if _, err := c.Platforms.List(context.Background(), &ListParams{Limit: 5}, WithHeader("X-Trace", "abc")); err != nil {
		t.Fatal(err)
	}
	if got := f.last().Header.Get("X-Trace"); got != "abc" {
		t.Errorf("X-Trace = %q", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Platforms.List(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestMediaUpload(t *testing.T) {
	f := newFakeAPI(t)
	var put recorded
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		put = recorded{Method: r.Method, Header: r.Header.Clone(), Body: string(body)}
		if r.ContentLength != int64(len(body)) {
			t.Errorf("ContentLength = %d, body %d bytes", r.ContentLength, len(body))
		}
	}))
	defer storage.Close()
	f.on("POST /api/media/uploads/direct", reply{status: 201, body: `{"id":"up_1","status":"pending","uploadUrl":"` + storage.URL +
		`/put","method":"PUT","headers":{"x-upload-token":"tok"},"limits":{"maxFiles":1,"maxSizeBytes":100,"mimeTypes":["video/mp4"]},` +
		`"createdAt":"2026-12-16T10:00:00Z","expiresAt":"2026-12-16T11:00:00Z"}`})
	f.on("GET /api/media/uploads/up_1",
		reply{body: `{"id":"up_1","status":"pending","files":[],"createdAt":"2026-12-16T10:00:00Z","expiresAt":"2026-12-16T11:00:00Z","completedAt":null,"error":null}`},
		reply{body: `{"id":"up_1","status":"completed","files":[{"url":"https://cdn.ampost.io/v.mp4","type":"video","mimeType":"video/mp4","sizeBytes":5,"width":1080,"height":1920,"durationSeconds":12.5}],` +
			`"createdAt":"2026-12-16T10:00:00Z","expiresAt":"2026-12-16T11:00:00Z","completedAt":"2026-12-16T10:00:05Z","error":null}`})

	path := filepath.Join(t.TempDir(), "Launch.MP4")
	if err := os.WriteFile(path, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	media, err := f.client().Media.UploadFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if put.Method != http.MethodPut || put.Body != "video" || put.Header.Get("x-content-type") != "video/mp4" ||
		put.Header.Get("x-upload-token") != "tok" || put.Header.Get("Authorization") != "" {
		t.Errorf("storage PUT = %+v", put)
	}
	if body := f.requests[0].Body; body != `{"fileName":"Launch.MP4"}` {
		t.Errorf("direct body = %q", body)
	}
	in := media.MediaInput()
	if in.URL != "https://cdn.ampost.io/v.mp4" || in.Type != "video" || in.Width != 1080 || in.DurationSeconds != 12.5 {
		t.Errorf("MediaInput = %+v", in)
	}
}

func TestMediaUploadFailures(t *testing.T) {
	f := newFakeAPI(t)
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "SignatureDoesNotMatch", http.StatusForbidden)
	}))
	defer storage.Close()
	f.on("POST /api/media/uploads/direct", reply{status: 201, body: `{"id":"up_2","status":"pending","uploadUrl":"` + storage.URL + `","method":"PUT","headers":{}}`})
	_, err := f.client().Media.Upload(context.Background(), strings.NewReader("img"), "a.png", "")
	var upErr *MediaUploadError
	if !errors.As(err, &upErr) || upErr.Reason != "upload_rejected" || upErr.UploadID != "up_2" || !strings.Contains(upErr.Message, "403") {
		t.Errorf("err = %v", err)
	}

	f.on("GET /api/media/uploads/up_3", reply{body: `{"id":"up_3","status":"failed","files":[],"error":"Unsupported codec"}`})
	_, err = f.client().Media.WaitForUpload(context.Background(), "up_3")
	if !errors.As(err, &upErr) || upErr.Reason != "failed" || !strings.Contains(upErr.Error(), "Unsupported codec") {
		t.Errorf("err = %v", err)
	}

	if _, err := f.client().Media.Upload(context.Background(), strings.NewReader("x"), "notes.txt", ""); err == nil || !strings.Contains(err.Error(), "MIME type") {
		t.Errorf("err = %v", err)
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	// Signed by the API's signWebhookPayload("whsec_test", 1765879200, body).
	body := []byte(`{"type":"post.published"}`)
	now := time.Unix(1765879200, 0)
	sig := "sha256=10a4842f84fd1c0775129eed84ecce005c327f8ae1547cde11df62d94269a75f"
	if !verifyWebhookSignature(body, "1765879200", sig, "whsec_test", now) {
		t.Error("a valid signature was refused")
	}
	if verifyWebhookSignature(body, "1765879200", sig, "whsec_other", now) {
		t.Error("a wrong secret was accepted")
	}
	if verifyWebhookSignature([]byte(`{"type":"post.failed"}`), "1765879200", sig, "whsec_test", now) {
		t.Error("a changed body was accepted")
	}
	if verifyWebhookSignature(body, "1765879200", sig, "whsec_test", now.Add(6*time.Minute)) {
		t.Error("an old timestamp was accepted")
	}
	if verifyWebhookSignature(body, "abc", sig, "whsec_test", now) || verifyWebhookSignature(body, "1765879200", "", "whsec_test", now) {
		t.Error("a malformed header was accepted")
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	cases := map[string]time.Duration{
		"2":                             2 * time.Second,
		"0.5":                           500 * time.Millisecond,
		"Wed, 16 Dec 2026 10:00:30 GMT": 30 * time.Second,
		"Wed, 16 Dec 2026 09:00:00 GMT": 0,
	}
	for value, want := range cases {
		if got, ok := parseRetryAfter(value, now); !ok || got != want {
			t.Errorf("parseRetryAfter(%q) = %v, %v; want %v", value, got, ok, want)
		}
	}
	if _, ok := parseRetryAfter("soon", now); ok {
		t.Error("parsed a bad value")
	}
}
