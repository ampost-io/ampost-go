// Package ampost is the official Go client for the Ampost API (https://ampost.io), the social media
// publishing API: publish, schedule and track posts on Instagram, Facebook, TikTok, Threads, X,
// YouTube, Pinterest, Bluesky, Telegram and Discord with one call. LinkedIn is coming soon.
//
// It has no dependencies outside the standard library (net/http, encoding/json, context).
//
// # Quick start
//
// Create an API key in Setup → API keys (https://ampost.io/app/settings/api-keys), connect an
// account in the dashboard, then:
//
//	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))
//	post, err := client.Posts.Create(ctx, &ampost.CreatePostRequest{
//		Text:       "Hello from the Ampost API",
//		Targets:    []ampost.PostTargetInput{{Platforms: []string{"bluesky", "threads"}}},
//		PublishNow: true,
//	})
//
// Leave out PublishNow for a draft, set ScheduledFor to schedule the post, or UseQueue for the
// platform set's next queue slot.
//
// # Services
//
// Each part of the API is a field of [Client] with one method per operation: Platforms, Accounts,
// Posts, Media, Workspace and Webhooks. Every method takes a [context.Context] first and returns a
// typed response. The full reference, with every field, is the API documentation at
// https://ampost.io/docs and the OpenAPI document at https://api.ampost.io/openapi.json.
//
// # Errors
//
// An error answer from the API is an [*APIError] with the HTTP status, a stable Code (for example
// VALIDATION_FAILED or POST_NOT_FOUND), the message and the request id:
//
//	var apiErr *ampost.APIError
//	if errors.As(err, &apiErr) {
//		log.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message, apiErr.RequestID)
//	}
//
// # Retries and idempotency
//
// The client retries a 429 (after Retry-After) and, for reads and calls with an Idempotency-Key, a 5xx
// or a network error. Operations that take an Idempotency-Key get a new one per call, kept across that
// call's retries, so a retried request never posts twice; pass [WithIdempotencyKey] to keep it across
// restarts too.
//
// # MCP server
//
// AI agents (Claude, ChatGPT, Cursor, VS Code) can use the same API through the hosted MCP server at
// https://api.ampost.io/mcp; see https://ampost.io/mcp-server.
package ampost
