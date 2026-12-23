# Ampost Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/ampost-io/ampost-go.svg)](https://pkg.go.dev/github.com/ampost-io/ampost-go)

The official Go client for the [Ampost API](https://ampost.io/docs?ref=github): publish, schedule
and track posts on Instagram, Facebook, LinkedIn, TikTok, Threads, X, YouTube, Pinterest, Bluesky, Telegram and
Discord with one call.

- Typed requests and responses for posts, accounts, platforms, media, webhooks and the workspace
- Retries on 429 and 5xx with `Retry-After`, automatic `Idempotency-Key`s, a structured `APIError`
- One-call media upload and webhook signature checks
- Go 1.22+, no dependencies outside the standard library (`net/http`, `encoding/json`, `context`)

## Install

```sh
go get github.com/ampost-io/ampost-go
```

## Quick start

Create an API key in [Setup → API keys](https://ampost.io/app/settings/api-keys?ref=github), connect
Bluesky and Threads in the [dashboard](https://ampost.io/app?ref=github), then:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ampost-io/ampost-go"
)

func main() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	post, err := client.Posts.Create(context.Background(), &ampost.CreatePostRequest{
		Text:       "Hello from the Ampost API 👋",
		Targets:    []ampost.PostTargetInput{{Platforms: []string{"bluesky", "threads"}}},
		PublishNow: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(post.ID, post.Status)
	for _, p := range post.PlatformPosts {
		fmt.Println(p.Platform, p.Status)
	}
}
```

Platforms use the API's names: `instagram`, `facebook`, `linkedin`, `tiktok`, `threads`,
`twitter` (X), `youtube`, `pinterest`, `bluesky`, `telegram`, `discord`. `client.Platforms.List`
returns each one's limits and options.

## Schedule a post

Leave out `PublishNow` for a draft, set `ScheduledFor`, or set `UseQueue` for the platform set's next
queue slot (scheduling and queues need a [paid plan](https://ampost.io/pricing?ref=github)):

```go
at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
post, err := client.Posts.Create(ctx, &ampost.CreatePostRequest{
	Text:         "See you at the launch",
	Targets:      []ampost.PostTargetInput{{Platforms: []string{"instagram", "facebook", "twitter"}}},
	Media:        []ampost.MediaInput{{URL: "https://example.com/launch.jpg", Type: "image"}},
	ScheduledFor: &at,
})
```

Check a post against every platform's rules and your accounts without creating it:

```go
result, err := client.Posts.Validate(ctx, &ampost.CreatePostRequest{
	Text:    strings.Repeat("x", 400),
	Targets: []ampost.PostTargetInput{{Platforms: []string{"bluesky"}}},
})
// result.Valid == false, with the reasons in result.Errors and result.Targets
```

## TikTok Direct Post

Upload the video, then post it with the privacy level the user picked (from the account's
`PlatformMetadata["privacyLevelOptions"]`) and `consent: true` once they agreed to TikTok's Music
Usage Confirmation:

```go
video, err := client.Media.UploadFile(ctx, "launch.mp4")
if err != nil {
	log.Fatal(err)
}
post, err := client.Posts.Create(ctx, &ampost.CreatePostRequest{
	Text:    "Behind the scenes of our launch",
	Targets: []ampost.PostTargetInput{{Platforms: []string{"tiktok"}}},
	Media:   []ampost.MediaInput{video.MediaInput()},
	Options: ampost.PostOptions{
		"tiktok": {"privacyLevel": "PUBLIC_TO_EVERYONE", "consent": true},
	},
	PublishNow: true,
})
```

`PostOptions` holds every platform's options, for example YouTube's
`{"title": "Launch day", "madeForKids": false}`; the fields are in the
[API docs](https://ampost.io/docs?ref=github).

## Media upload

`Media.UploadFile` (or `Media.Upload` with an `io.Reader`) sends the file straight to storage (your
API key is not sent there), waits until Ampost has checked it and returns the file; pass
`file.MediaInput()` in `Media`. Public URLs work without an upload. For files on a user's device, show
`UploadPageURL` from `Media.UploadCreate` and call `Media.WaitForUpload`. A refused or expired upload
returns a `*ampost.MediaUploadError` with a `Reason`.

## Errors

Every API error is `{"error": {"code", "message", "details"}}`, returned as an `*ampost.APIError`:

```go
_, err := client.Posts.Create(ctx, req)
var apiErr *ampost.APIError
if errors.As(err, &apiErr) {
	switch apiErr.Code {
	case "CONTENT_TOO_LONG", "VALIDATION_FAILED":
		fmt.Println(apiErr.Message, apiErr.Details["issues"])
	case "RATE_LIMITED", "QUOTA_EXCEEDED":
		wait, _ := apiErr.RetryAfter()
		fmt.Println("retry in", wait)
	default:
		fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message, apiErr.RequestID)
	}
}
```

| Status | Typical `Code` |
| ------ | -------------- |
| 400 | `VALIDATION_FAILED`, `CONTENT_TOO_LONG`, `PLATFORM_NOT_CONNECTED` |
| 401 | `UNAUTHORIZED` |
| 403 | `INSUFFICIENT_SCOPE`, `UPGRADE_REQUIRED`, `PLATFORM_COMING_SOON` |
| 404 | `POST_NOT_FOUND`, `ACCOUNT_NOT_FOUND` |
| 409 | `INVALID_STATUS_TRANSITION`, `IDEMPOTENCY_KEY_REUSED` |
| 429 | `RATE_LIMITED`, `QUOTA_EXCEEDED` |
| 5xx | `INTERNAL_ERROR`, `PLATFORM_REQUEST_FAILED` |

Quote `RequestID` when you contact support. Every code is listed in
[the docs](https://ampost.io/docs?ref=github#errors). A post that was accepted can still fail on one
platform: check `post.PlatformPosts[i].Status` and `.Error`, or subscribe to webhooks.

## Idempotency and retries

`Posts.Create`, `Posts.Publish`, `Posts.Retry`, `Accounts.Connect` and `Webhooks.Create` send an
`Idempotency-Key`: a new one per call, kept across that call's retries, so a retried request never
posts twice. To stay safe across restarts too (a cron job, a queue worker), pass your own:

```go
client.Posts.Create(ctx, req, ampost.WithIdempotencyKey("release-v1.4.0"))
```

| What happened | Retried? |
| ------------- | -------- |
| 429 `RATE_LIMITED`, `QUOTA_EXCEEDED` | Yes, after `Retry-After`, if it is under 60 s (`WithMaxRetryDelay`) |
| 409 `IDEMPOTENCY_REQUEST_IN_PROGRESS` | Yes |
| 5xx, timeout, network error | Reads and calls with an `Idempotency-Key` only |
| Anything else | No |

Waits without `Retry-After` back off from 0.5 s to 8 s; the context cancels them. Two retries by
default: `WithMaxRetries` on the client, `WithRetries` per call.

## Configuration

```go
client := ampost.NewClient(
	"amp_...",                                // empty: AMPOST_API_KEY
	ampost.WithBaseURL("https://api.ampost.io"), // default: AMPOST_BASE_URL, else this
	ampost.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	ampost.WithMaxRetries(3),
	ampost.WithUserAgent("my-app/1.2"),
)
```

A key has scopes (`posts:write`, `accounts:read`, ...) and can be limited to some platform sets; a call
outside them is a 403 `INSUFFICIENT_SCOPE` or `PLATFORM_SET_NOT_ALLOWED`. `client.Workspace.Get` shows
the key's scopes. Lists take `Limit` and `Offset`; `Pagination.HasMore` says whether more follow.

## Webhooks

```go
webhook, err := client.Webhooks.Create(ctx, &ampost.CreateWebhookRequest{
	URL:    "https://example.com/ampost/webhooks",
	Events: []string{"post.published", "post.failed", "account.needs_reconnect"},
})
secret := webhook.Secret // shown only in this response: store it
```

Check each delivery on the raw body, before decoding it:

```go
func handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if !ampost.VerifyWebhookSignature(body, r.Header.Get("Ampost-Timestamp"),
		r.Header.Get("Ampost-Signature"), os.Getenv("AMPOST_WEBHOOK_SECRET")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	// json.Unmarshal(body, &event) ...
}
```

Events and their `data` are in [webhooks](https://ampost.io/docs?ref=github#webhooks).

## Operations

| Method | Endpoint |
| ------ | -------- |
| `Platforms.List` | `GET /api/platforms` |
| `Accounts.List`, `Get`, `Disconnect` | `GET /api/accounts`, `GET`/`DELETE /api/accounts/{id}` |
| `Accounts.Connect`, `ConnectStatus` | `POST /api/accounts/connect`, `GET /api/accounts/connect/{id}` |
| `Posts.Create`, `List`, `Validate` | `POST`/`GET /api/posts`, `POST /api/posts/validate` |
| `Posts.Get`, `Update`, `Discard` (`Delete` is its deprecated alias) | `GET`/`PATCH`/`DELETE /api/posts/{id}` |
| `Posts.Publish`, `Retry`, `Unpublish` | `POST /api/posts/{id}/publish`, `/retry`, `/unpublish` |
| `Media.UploadDirect`, `UploadCreate`, `UploadStatus` | `POST /api/media/uploads/direct`, `POST /api/media/uploads`, `GET /api/media/uploads/{id}` |
| `Workspace.Get` | `GET /api/workspaces/current` |
| `Webhooks.List`, `Create`, `Delete` | `GET`/`POST /api/webhooks/endpoints`, `DELETE /api/webhooks/endpoints/{id}` |

The rest of the API (analytics, platform sets and queues, approvals, CSV import) is in the
[API docs](https://ampost.io/docs?ref=github) and the [OpenAPI document](https://api.ampost.io/openapi.json);
the [Node](https://github.com/ampost-io/ampost-node), [Python](https://github.com/ampost-io/ampost-python)
and [Ruby](https://github.com/ampost-io/ampost-ruby) SDKs cover every endpoint.

AI agents can use the same API through the hosted [MCP server](https://ampost.io/mcp-server?ref=github)
at `https://api.ampost.io/mcp`.

## Development

```sh
go vet ./...
go test ./...
```

In the Ampost monorepo, `spec_test.go` also checks every method and every struct field against the
API's OpenAPI document; in this repo those tests skip.

## Links

- [Ampost](https://ampost.io?ref=github), [API docs](https://ampost.io/docs?ref=github) and [llms.txt](https://ampost.io/llms.txt?ref=github)
- [MCP server](https://ampost.io/mcp-server?ref=github)
- [Pricing](https://ampost.io/pricing?ref=github)
- [Facts](https://ampost.io/facts?ref=github): prices, limits and supported networks
- [Node.js SDK](https://github.com/ampost-io/ampost-node), [Python SDK](https://github.com/ampost-io/ampost-python), [Ruby SDK](https://github.com/ampost-io/ampost-ruby), [CLI](https://github.com/ampost-io/ampost-cli)

## License

MIT
