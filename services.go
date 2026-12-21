package ampost

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// PlatformsService reads platform rules. Scope: posts:read.
type PlatformsService struct{ client *Client }

// List returns every platform with its rules: text length, media, first comments, threads and
// options. GET /api/platforms.
func (s *PlatformsService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*PlatformList, error) {
	out := new(PlatformList)
	op := operation{method: http.MethodGet, path: "/api/platforms", query: params.values()}
	return out, s.client.do(ctx, op, out, opts)
}

// AccountsService manages social accounts. Scopes: accounts:read, accounts:write.
type AccountsService struct{ client *Client }

// List returns your social accounts and their health (can post, needs reconnect).
// GET /api/accounts.
func (s *AccountsService) List(ctx context.Context, params *AccountListParams, opts ...RequestOption) (*AccountList, error) {
	q := url.Values{}
	if params != nil {
		setQuery(q, "platform", params.Platform)
		setQuery(q, "platformSetId", params.PlatformSetID)
		setQuery(q, "status", params.Status)
		setPage(q, params.Limit, params.Offset)
	}
	out := new(AccountList)
	return out, s.client.do(ctx, operation{method: http.MethodGet, path: "/api/accounts", query: q}, out, opts)
}

// Get returns one social account, including a revoked one. GET /api/accounts/{accountId}.
func (s *AccountsService) Get(ctx context.Context, accountID string, opts ...RequestOption) (*Account, error) {
	out := new(Account)
	op := operation{method: http.MethodGet, path: "/api/accounts/" + url.PathEscape(accountID)}
	return out, s.client.do(ctx, op, out, opts)
}

// Connect creates a short-lived Ampost-hosted link (ConnectURL) where the user connects a social
// account; poll [AccountsService.ConnectStatus] for the result. POST /api/accounts/connect.
func (s *AccountsService) Connect(ctx context.Context, req *ConnectAccountRequest, opts ...RequestOption) (*ConnectRequestCreated, error) {
	if req == nil {
		req = &ConnectAccountRequest{}
	}
	out := new(ConnectRequestCreated)
	op := operation{method: http.MethodPost, path: "/api/accounts/connect", body: req, idempotent: true}
	return out, s.client.do(ctx, op, out, opts)
}

// ConnectStatus reads a connection request: pending, awaiting_selection, connected, failed or
// expired. GET /api/accounts/connect/{connectRequestId}.
func (s *AccountsService) ConnectStatus(ctx context.Context, connectRequestID string, opts ...RequestOption) (*ConnectRequest, error) {
	out := new(ConnectRequest)
	op := operation{method: http.MethodGet, path: "/api/accounts/connect/" + url.PathEscape(connectRequestID)}
	return out, s.client.do(ctx, op, out, opts)
}

// Disconnect disconnects an account and revokes Ampost's access at the platform.
// DELETE /api/accounts/{accountId}.
func (s *AccountsService) Disconnect(ctx context.Context, accountID string, opts ...RequestOption) (*DisconnectedAccount, error) {
	out := new(DisconnectedAccount)
	op := operation{method: http.MethodDelete, path: "/api/accounts/" + url.PathEscape(accountID)}
	return out, s.client.do(ctx, op, out, opts)
}

// PostsService creates and manages posts. Scopes: posts:read, posts:write (or posts:propose for drafts
// in approval mode).
type PostsService struct{ client *Client }

// Create creates a post for one or more platforms: a draft, scheduled (ScheduledFor), queued
// (UseQueue) or published now (PublishNow). It takes an Idempotency-Key. POST /api/posts.
func (s *PostsService) Create(ctx context.Context, req *CreatePostRequest, opts ...RequestOption) (*CreatedPost, error) {
	out := new(CreatedPost)
	op := operation{method: http.MethodPost, path: "/api/posts", body: req, idempotent: true}
	return out, s.client.do(ctx, op, out, opts)
}

// Validate checks a Create request against every platform's rules and your accounts without creating,
// counting or publishing anything. POST /api/posts/validate.
func (s *PostsService) Validate(ctx context.Context, req *CreatePostRequest, opts ...RequestOption) (*PostValidation, error) {
	out := new(PostValidation)
	op := operation{method: http.MethodPost, path: "/api/posts/validate", body: req}
	return out, s.client.do(ctx, op, out, opts)
}

// Get returns one post with its status and the result per account (PlatformPosts).
// GET /api/posts/{postId}.
func (s *PostsService) Get(ctx context.Context, postID string, opts ...RequestOption) (*Post, error) {
	out := new(Post)
	return out, s.client.do(ctx, operation{method: http.MethodGet, path: postPath(postID, "")}, out, opts)
}

// List returns your posts, newest first. GET /api/posts.
func (s *PostsService) List(ctx context.Context, params *PostListParams, opts ...RequestOption) (*PostList, error) {
	q := url.Values{}
	if params != nil {
		setQuery(q, "status", params.Status)
		setQuery(q, "platform", params.Platform)
		setQuery(q, "platformSetId", params.PlatformSetID)
		setQuery(q, "search", params.Search)
		setQuery(q, "approvalStatus", params.ApprovalStatus)
		setPage(q, params.Limit, params.Offset)
	}
	out := new(PostList)
	return out, s.client.do(ctx, operation{method: http.MethodGet, path: "/api/posts", query: q}, out, opts)
}

// Publish publishes a draft or scheduled post to all its accounts now. It takes an Idempotency-Key.
// POST /api/posts/{postId}/publish.
func (s *PostsService) Publish(ctx context.Context, postID string, opts ...RequestOption) (*Post, error) {
	out := new(Post)
	op := operation{method: http.MethodPost, path: postPath(postID, "/publish"), idempotent: true}
	return out, s.client.do(ctx, op, out, opts)
}

// Update changes a draft or scheduled post. PATCH /api/posts/{postId}.
func (s *PostsService) Update(ctx context.Context, postID string, req *UpdatePostRequest, opts ...RequestOption) (*Post, error) {
	if req == nil {
		req = &UpdatePostRequest{}
	}
	out := new(Post)
	op := operation{method: http.MethodPatch, path: postPath(postID, ""), body: req}
	return out, s.client.do(ctx, op, out, opts)
}

// Retry publishes again to the accounts that failed, or only to accountIDs. It takes an
// Idempotency-Key. POST /api/posts/{postId}/retry.
func (s *PostsService) Retry(ctx context.Context, postID string, accountIDs []string, opts ...RequestOption) (*Post, error) {
	out := new(Post)
	op := operation{method: http.MethodPost, path: postPath(postID, "/retry"), body: accountsBody(accountIDs), idempotent: true}
	return out, s.client.do(ctx, op, out, opts)
}

// Unpublish takes a published post down from the platforms, or only from accountIDs.
// POST /api/posts/{postId}/unpublish.
func (s *PostsService) Unpublish(ctx context.Context, postID string, accountIDs []string, opts ...RequestOption) (*Post, error) {
	out := new(Post)
	op := operation{method: http.MethodPost, path: postPath(postID, "/unpublish"), body: accountsBody(accountIDs)}
	return out, s.client.do(ctx, op, out, opts)
}

// Discard discards a post that has not been published, including a scheduled one; the post stays
// readable with status "discarded" (a published post is taken down with Unpublish).
// DELETE /api/posts/{postId} (operation posts_discard).
func (s *PostsService) Discard(ctx context.Context, postID string, opts ...RequestOption) (*Post, error) {
	out := new(Post)
	return out, s.client.do(ctx, operation{method: http.MethodDelete, path: postPath(postID, "")}, out, opts)
}

// Delete sends the same request as Discard.
//
// Deprecated: use Discard. The operation posts_delete was renamed to posts_discard.
func (s *PostsService) Delete(ctx context.Context, postID string, opts ...RequestOption) (*Post, error) {
	return s.Discard(ctx, postID, opts...)
}

// WorkspaceService reads the workspace.
type WorkspaceService struct{ client *Client }

// Get returns the workspace the API key acts in, the key's scopes, your role and the members.
// GET /api/workspaces/current.
func (s *WorkspaceService) Get(ctx context.Context, opts ...RequestOption) (*Workspace, error) {
	out := new(Workspace)
	return out, s.client.do(ctx, operation{method: http.MethodGet, path: "/api/workspaces/current"}, out, opts)
}

// WebhooksService manages webhooks. Scope: webhooks:write.
type WebhooksService struct{ client *Client }

// List returns your webhooks. GET /api/webhooks/endpoints.
func (s *WebhooksService) List(ctx context.Context, params *ListParams, opts ...RequestOption) (*WebhookList, error) {
	out := new(WebhookList)
	op := operation{method: http.MethodGet, path: "/api/webhooks/endpoints", query: params.values()}
	return out, s.client.do(ctx, op, out, opts)
}

// Create sends post and account events to an https URL. The answer's Secret is shown only once: store
// it to check signatures with [VerifyWebhookSignature]. It takes an Idempotency-Key.
// POST /api/webhooks/endpoints.
func (s *WebhooksService) Create(ctx context.Context, req *CreateWebhookRequest, opts ...RequestOption) (*Webhook, error) {
	out := new(Webhook)
	op := operation{method: http.MethodPost, path: "/api/webhooks/endpoints", body: req, idempotent: true}
	return out, s.client.do(ctx, op, out, opts)
}

// Delete deletes a webhook and its delivery log. DELETE /api/webhooks/endpoints/{webhookId}.
func (s *WebhooksService) Delete(ctx context.Context, webhookID string, opts ...RequestOption) (*Deleted, error) {
	out := new(Deleted)
	op := operation{method: http.MethodDelete, path: "/api/webhooks/endpoints/" + url.PathEscape(webhookID)}
	return out, s.client.do(ctx, op, out, opts)
}

func postPath(postID, suffix string) string {
	return "/api/posts/" + url.PathEscape(postID) + suffix
}

// accountsBody is the body of retry and unpublish: all accounts when accountIDs is empty.
func accountsBody(accountIDs []string) any {
	if len(accountIDs) == 0 {
		return struct{}{}
	}
	return struct {
		AccountIDs []string `json:"accountIds"`
	}{accountIDs}
}

func setQuery(q url.Values, name, value string) {
	if value != "" {
		q.Set(name, value)
	}
}

func setPage(q url.Values, limit, offset int) {
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
}
