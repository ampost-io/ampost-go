package ampost

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ErrMissingAPIKey is returned by every call when the client has no API key: pass one to [NewClient]
// or set AMPOST_API_KEY. Create one at https://ampost.io/app/settings/api-keys.
var ErrMissingAPIKey = errors.New("ampost: missing API key: pass it to NewClient or set AMPOST_API_KEY")

// APIError is an error answer from the API: `{"error": {"code", "message", "details"}}`.
//
// Code is stable (for example VALIDATION_FAILED, CONTENT_TOO_LONG, POST_NOT_FOUND, INSUFFICIENT_SCOPE,
// RATE_LIMITED); every code is listed at https://ampost.io/docs#errors.
type APIError struct {
	// StatusCode is the HTTP status.
	StatusCode int
	// Code is the stable error code, or HTTP_<status> when the body has none.
	Code string
	// Message is the API's message.
	Message string
	// Details has more about the error, for example "issues" for a 400.
	Details map[string]any
	// RequestID is X-Request-Id: quote it when you contact support.
	RequestID string
	// Header holds the response headers.
	Header http.Header
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ampost: %d %s: %s", e.StatusCode, e.Code, e.Message)
}

// RetryAfter is the wait the API asked for (Retry-After, in seconds or as an HTTP date), and whether
// it sent one.
func (e *APIError) RetryAfter() (time.Duration, bool) {
	return parseRetryAfter(e.Header.Get("Retry-After"), time.Now())
}

// MediaUploadError is returned by [MediaService.Upload] and [MediaService.WaitForUpload] when an
// upload did not end with a usable file.
type MediaUploadError struct {
	// Reason is upload_rejected (storage refused the PUT), failed or expired (the upload's status),
	// or timeout (still processing).
	Reason string
	// UploadID is the upload's id.
	UploadID string
	// Message says what happened.
	Message string
}

func (e *MediaUploadError) Error() string {
	return "ampost: " + e.Message
}

func newAPIError(res *http.Response, body []byte) *APIError {
	e := &APIError{
		StatusCode: res.StatusCode,
		Code:       "HTTP_" + strconv.Itoa(res.StatusCode),
		Message:    "Request failed",
		RequestID:  res.Header.Get("X-Request-Id"),
		Header:     res.Header,
	}
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		if text := strings.TrimSpace(string(body)); text != "" {
			e.Message = truncate(text, 500)
		}
		return e
	}
	var detail struct {
		Code    any            `json:"code"`
		Message any            `json:"message"`
		Details map[string]any `json:"details"`
	}
	var text string
	switch {
	case json.Unmarshal(envelope.Error, &text) == nil && text != "":
		// A few edge routes answer {"error": "message"}.
		e.Message = text
	case json.Unmarshal(envelope.Error, &detail) == nil:
		if code, ok := detail.Code.(string); ok && code != "" {
			e.Code = code
		}
		if message, ok := detail.Message.(string); ok && message != "" {
			e.Message = message
		}
		e.Details = detail.Details
	}
	return e
}

// parseRetryAfter reads Retry-After as delta-seconds or an HTTP date.
func parseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseFloat(value, 64); err == nil {
		if seconds < 0 {
			seconds = 0
		}
		return time.Duration(seconds * float64(time.Second)), true
	}
	if date, err := http.ParseTime(value); err == nil {
		wait := date.Sub(now)
		if wait < 0 {
			wait = 0
		}
		return wait, true
	}
	return 0, false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
