package ampost

import "time"

// Field names follow the API's JSON (https://ampost.io/docs). Platforms are the API's names:
// instagram, facebook, linkedin, tiktok, threads, twitter (X), discord, telegram, bluesky, youtube,
// pinterest. Objects whose shape depends on the platform are map[string]any.

// Pagination describes one page of a list.
type Pagination struct {
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	Total   int  `json:"total"`
	HasMore bool `json:"hasMore"`
}

// Platform is one platform with its rules, from [PlatformsService.List].
type Platform struct {
	Platform      string              `json:"platform"`
	Name          string              `json:"name"`
	Availability  string              `json:"availability"` // available or coming_soon
	Text          PlatformText        `json:"text"`
	Link          Supported           `json:"link"`
	Scheduling    Supported           `json:"scheduling"`
	Unpublish     Supported           `json:"unpublish"`
	EditPublished Supported           `json:"editPublished"`
	FirstComment  PlatformComment     `json:"firstComment"`
	Thread        PlatformThread      `json:"thread"`
	AltText       PlatformAltText     `json:"altText"`
	Media         PlatformMedia       `json:"media"`
	Placements    *PlatformPlacements `json:"placements"`
	// Options describes the platform's fields in [PostOptions].
	Options map[string]any `json:"options"`
}

// PlatformText is a platform's text limit.
type PlatformText struct {
	MaxLength int `json:"maxLength"`
}

// Supported says whether a platform supports a feature.
type Supported struct {
	Supported bool `json:"supported"`
}

// PlatformComment is a platform's first-comment rule.
type PlatformComment struct {
	Supported bool    `json:"supported"`
	MaxLength *int    `json:"maxLength"`
	Note      *string `json:"note"`
}

// PlatformThread is a platform's thread rule.
type PlatformThread struct {
	Supported bool `json:"supported"`
	MaxItems  *int `json:"maxItems"`
}

// PlatformAltText is a platform's alt-text rule.
type PlatformAltText struct {
	Supported     bool     `json:"supported"`
	MaxLength     *int     `json:"maxLength"`
	MediaTypes    []string `json:"mediaTypes"`
	Placements    []string `json:"placements"`
	FirstItemOnly bool     `json:"firstItemOnly"`
}

// PlatformMedia is a platform's media rules.
type PlatformMedia struct {
	Required                bool             `json:"required"`
	Types                   []string         `json:"types"`
	MaxItems                int              `json:"maxItems"`
	MaxImages               int              `json:"maxImages"`
	MaxVideos               int              `json:"maxVideos"`
	MixedTypes              bool             `json:"mixedTypes"`
	MaxImageSizeBytes       *int64           `json:"maxImageSizeBytes"`
	MaxVideoSizeBytes       *int64           `json:"maxVideoSizeBytes"`
	MaxVideoDurationSeconds *float64         `json:"maxVideoDurationSeconds"`
	MimeTypes               map[string]any   `json:"mimeTypes"`
	RequiredFields          map[string]any   `json:"requiredFields"`
	Dimensions              []map[string]any `json:"dimensions"`
	Conversion              []map[string]any `json:"conversion"`
}

// PlatformPlacements lists a platform's placements (feed, reels, stories, ...).
type PlatformPlacements struct {
	Values              []string       `json:"values"`
	ByMediaShape        map[string]any `json:"byMediaShape"`
	DefaultByMediaShape map[string]any `json:"defaultByMediaShape"`
}

// PlatformList is a page of platforms.
type PlatformList struct {
	Data       []Platform `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// Account is a connected social account.
type Account struct {
	ID                string         `json:"id"`
	Platform          string         `json:"platform"`
	PlatformSetID     *string        `json:"platformSetId"`
	PlatformAccountID *string        `json:"platformAccountId"`
	Username          *string        `json:"username"`
	AvatarURL         *string        `json:"avatarUrl"`
	Status            string         `json:"status"` // active or revoked
	Scopes            []string       `json:"scopes"`
	TokenExpiresAt    *time.Time     `json:"tokenExpiresAt"`
	TokenHealth       string         `json:"tokenHealth"`
	Health            AccountHealth  `json:"health"`
	PlatformMetadata  map[string]any `json:"platformMetadata"`
	Analytics         map[string]any `json:"analytics"`
	CreatedAt         time.Time      `json:"createdAt"`
	UpdatedAt         *time.Time     `json:"updatedAt"`
	LastUsedAt        *time.Time     `json:"lastUsedAt"`
}

// AccountHealth says whether an account can post.
type AccountHealth struct {
	CanPost        bool             `json:"canPost"`
	NeedsReconnect bool             `json:"needsReconnect"`
	Issues         []map[string]any `json:"issues"`
}

// AccountList is a page of accounts.
type AccountList struct {
	Data       []Account  `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// DisconnectedAccount is an account after [AccountsService.Disconnect].
type DisconnectedAccount struct {
	Account
	// ProviderRevoked says whether the platform confirmed that Ampost's access was revoked.
	ProviderRevoked bool `json:"providerRevoked"`
	// ProviderAccessSettings is where the user removes the access at the platform themselves, when
	// the platform has no revoke call.
	ProviderAccessSettings *string `json:"providerAccessSettings"`
}

// ConnectAccountRequest asks for a link that connects (or reconnects) a social account.
type ConnectAccountRequest struct {
	Platform                  string `json:"platform,omitempty"`
	PlatformSetID             string `json:"platformSetId,omitempty"`
	AccountID                 string `json:"accountId,omitempty"` // reconnect this account
	ExpectedUsername          string `json:"expectedUsername,omitempty"`
	ExpectedPlatformAccountID string `json:"expectedPlatformAccountId,omitempty"`
	RedirectURL               string `json:"redirectUrl,omitempty"`
	State                     string `json:"state,omitempty"`
}

// ConnectRequestCreated holds ConnectURL, the Ampost-hosted page where the user connects the account.
type ConnectRequestCreated struct {
	ID                        string    `json:"id"`
	Platform                  string    `json:"platform"`
	PlatformSetID             string    `json:"platformSetId"`
	Status                    string    `json:"status"`
	ReconnectAccountID        *string   `json:"reconnectAccountId"`
	ExpectedPlatformAccountID *string   `json:"expectedPlatformAccountId"`
	ExpectedUsername          *string   `json:"expectedUsername"`
	RedirectURL               *string   `json:"redirectUrl"`
	ConnectURL                string    `json:"connectUrl"`
	CreatedAt                 time.Time `json:"createdAt"`
	ExpiresAt                 time.Time `json:"expiresAt"`
}

// ConnectRequest is the state of a connection request: pending, awaiting_selection, connected,
// failed or expired.
type ConnectRequest struct {
	ID                        string         `json:"id"`
	Platform                  string         `json:"platform"`
	PlatformSetID             string         `json:"platformSetId"`
	Status                    string         `json:"status"`
	AccountID                 *string        `json:"accountId"`
	ReconnectAccountID        *string        `json:"reconnectAccountId"`
	ExpectedPlatformAccountID *string        `json:"expectedPlatformAccountId"`
	ExpectedUsername          *string        `json:"expectedUsername"`
	RedirectURL               *string        `json:"redirectUrl"`
	Error                     map[string]any `json:"error"`
	CreatedAt                 time.Time      `json:"createdAt"`
	ExpiresAt                 time.Time      `json:"expiresAt"`
	CompletedAt               *time.Time     `json:"completedAt"`
	UpdatedAt                 time.Time      `json:"updatedAt"`
}

// PostOptions holds per-platform options, keyed by platform. The fields of each platform are in
// [Platform].Options and at https://ampost.io/docs, for example:
//
//	ampost.PostOptions{
//		"tiktok":  {"privacyLevel": "PUBLIC_TO_EVERYONE", "consent": true},
//		"youtube": {"title": "Launch day", "madeForKids": false},
//	}
type PostOptions map[string]map[string]any

// PostTargetInput picks where a post goes: Platforms in the platform set PlatformSetID (default: the
// workspace's default set).
type PostTargetInput struct {
	PlatformSetID string   `json:"platformSetId,omitempty"`
	Platforms     []string `json:"platforms"`
}

// MediaInput is one image or video for a post: a public URL, or a file from [MediaService.Upload].
type MediaInput struct {
	URL             string  `json:"url"`
	Type            string  `json:"type"` // image or video
	MimeType        string  `json:"mimeType,omitempty"`
	SizeBytes       int64   `json:"sizeBytes,omitempty"`
	Width           int     `json:"width,omitempty"`
	Height          int     `json:"height,omitempty"`
	DurationSeconds float64 `json:"durationSeconds,omitempty"`
	AltText         string  `json:"altText,omitempty"`
	ThumbnailURL    string  `json:"thumbnailUrl,omitempty"`
}

// ThreadItemInput is one reply in a thread (X, Threads, Bluesky).
type ThreadItemInput struct {
	Text  string             `json:"text,omitempty"`
	Media []ThreadMediaInput `json:"media,omitempty"`
}

// ThreadMediaInput is an image or video in a thread item.
type ThreadMediaInput struct {
	URL     string `json:"url"`
	Type    string `json:"type"`
	AltText string `json:"altText,omitempty"`
}

// CreatePostRequest is the body of [PostsService.Create] and [PostsService.Validate].
//
// Leave out PublishNow, ScheduledFor and UseQueue for a draft.
type CreatePostRequest struct {
	Targets      []PostTargetInput `json:"targets"`
	Text         string            `json:"text,omitempty"`
	FirstComment string            `json:"firstComment,omitempty"`
	LinkURL      string            `json:"linkUrl,omitempty"`
	Media        []MediaInput      `json:"media,omitempty"`
	MediaFit     string            `json:"mediaFit,omitempty"` // pad (default), crop or none
	Thread       []ThreadItemInput `json:"thread,omitempty"`
	Options      PostOptions       `json:"options,omitempty"`
	ScheduledFor *time.Time        `json:"scheduledFor,omitempty"`
	PublishNow   bool              `json:"publishNow,omitempty"`
	UseQueue     bool              `json:"useQueue,omitempty"`
	Metadata     map[string]any    `json:"metadata,omitempty"`
}

// UpdatePostRequest changes a draft or scheduled post. Nil fields stay as they are.
type UpdatePostRequest struct {
	Targets      []PostTargetInput  `json:"targets,omitempty"`
	Text         *string            `json:"text,omitempty"`
	FirstComment *string            `json:"firstComment,omitempty"`
	LinkURL      *string            `json:"linkUrl,omitempty"`
	Media        *[]MediaInput      `json:"media,omitempty"`
	MediaFit     *string            `json:"mediaFit,omitempty"`
	Thread       *[]ThreadItemInput `json:"thread,omitempty"`
	Options      PostOptions        `json:"options,omitempty"`
	ScheduledFor *time.Time         `json:"scheduledFor,omitempty"`
}

// Post is a post with its result on each account.
type Post struct {
	ID                 string           `json:"id"`
	Status             string           `json:"status"` // draft, scheduled, queued, posting, published, partial, failed, discarded, deleted
	Targets            []PostTarget     `json:"targets"`
	Platforms          []string         `json:"platforms"`
	Text               string           `json:"text"`
	FirstComment       *string          `json:"firstComment"`
	LinkURL            *string          `json:"linkUrl"`
	Media              []Media          `json:"media"`
	MediaFit           string           `json:"mediaFit"`
	Thread             []map[string]any `json:"thread"`
	Options            PostOptions      `json:"options"`
	ScheduledFor       *time.Time       `json:"scheduledFor"`
	QueuePlatformSetID *string          `json:"queuePlatformSetId"`
	Source             *string          `json:"source"`
	CreatedBy          string           `json:"createdBy"`
	Metadata           map[string]any   `json:"metadata"`
	Approval           map[string]any   `json:"approval,omitempty"`
	// PlatformPosts holds the result on each account: status, publishedUrl, error.
	PlatformPosts []PlatformPost `json:"platformPosts"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

// PostTarget is where a post goes.
type PostTarget struct {
	PlatformSetID *string  `json:"platformSetId"`
	Platforms     []string `json:"platforms"`
}

// Media is an image or video of a post.
type Media struct {
	URL             string   `json:"url"`
	Type            string   `json:"type"`
	MimeType        string   `json:"mimeType"`
	SizeBytes       *int64   `json:"sizeBytes"`
	Width           *int     `json:"width"`
	Height          *int     `json:"height"`
	DurationSeconds *float64 `json:"durationSeconds"`
	AltText         *string  `json:"altText"`
	ThumbnailURL    *string  `json:"thumbnailUrl"`
}

// PlatformPost is a post's result on one account.
type PlatformPost struct {
	Platform        string             `json:"platform"`
	AccountID       string             `json:"accountId"`
	PlatformSetID   *string            `json:"platformSetId"`
	Status          string             `json:"status"` // draft, pending, uploading, processing, publishing, published, failed, cancelled, deleted
	PlatformPostID  *string            `json:"platformPostId"`
	PublishedURL    *string            `json:"publishedUrl"`
	Text            *string            `json:"text"`
	Error           *PlatformPostError `json:"error"`
	Notice          *PlatformPostError `json:"notice"`
	Warnings        []string           `json:"warnings"`
	Attempts        int                `json:"attempts"`
	NextAttemptAt   *time.Time         `json:"nextAttemptAt"`
	FirstComment    map[string]any     `json:"firstComment"`
	MediaTransforms []map[string]any   `json:"mediaTransforms"`
	Thread          []map[string]any   `json:"thread"`
	CreatedAt       time.Time          `json:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt"`
}

// PlatformPostError is why a platform refused a post (or a notice about it).
type PlatformPostError struct {
	Code            string         `json:"code"`
	Message         string         `json:"message"`
	Retryable       bool           `json:"retryable"`
	PlatformCode    *float64       `json:"platformCode"`
	PlatformSubcode *float64       `json:"platformSubcode"`
	Details         map[string]any `json:"details"`
}

// CreatedPost is the answer of [PostsService.Create].
type CreatedPost struct {
	Post
	// XUnits is what the post costs of the X quota, per platform set, when it goes to X.
	XUnits []map[string]any `json:"xUnits,omitempty"`
	// ScheduledPosts is the scheduled-post count after it, when it is scheduled on a plan with a
	// limit (Free 5 per 30 days).
	ScheduledPosts *QuotaAllowance `json:"scheduledPosts,omitempty"`
	// Warnings is what will fail at publish time unless fixed before, for scheduled or queued posts.
	Warnings []ValidationIssue `json:"warnings,omitempty"`
}

// PostList is a page of posts.
type PostList struct {
	Data       []Post     `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// PostListParams filters [PostsService.List].
type PostListParams struct {
	Status         string // draft, scheduled, queued, posting, published, partial, failed, ...
	Platform       string
	PlatformSetID  string
	Search         string
	ApprovalStatus string
	Limit          int
	Offset         int
}

// AccountListParams filters [AccountsService.List].
type AccountListParams struct {
	Platform      string
	PlatformSetID string
	Status        string // active or revoked
	Limit         int
	Offset        int
}

// PostValidation is the answer of [PostsService.Validate].
type PostValidation struct {
	Valid        bool                   `json:"valid"`
	Errors       []ValidationIssue      `json:"errors"`
	Warnings     []ValidationIssue      `json:"warnings"`
	ScheduledFor *time.Time             `json:"scheduledFor"`
	Targets      []PostValidationTarget `json:"targets"`
	// ScheduledPosts is the scheduled-post count before it, when it schedules on a plan with a limit
	// (Free 5 per 30 days).
	ScheduledPosts *QuotaAllowance `json:"scheduledPosts,omitempty"`
}

// PostValidationTarget is the validation result for one platform (and account).
type PostValidationTarget struct {
	Platform        string            `json:"platform"`
	PlatformSetID   *string           `json:"platformSetId"`
	AccountID       *string           `json:"accountId"`
	Valid           bool              `json:"valid"`
	Errors          []ValidationIssue `json:"errors"`
	Warnings        []ValidationIssue `json:"warnings"`
	MediaConversion []map[string]any  `json:"mediaConversion"`
	XUnits          map[string]any    `json:"xUnits"`
}

// ValidationIssue is one problem (or warning) found by validation.
type ValidationIssue struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

// CreateMediaUploadRequest starts an upload.
type CreateMediaUploadRequest struct {
	FileName string `json:"fileName,omitempty"`
}

// MediaUploadCreated is an upload for a user: show UploadPageURL, then call
// [MediaService.WaitForUpload].
type MediaUploadCreated struct {
	ID            string            `json:"id"`
	Status        string            `json:"status"`
	UploadPageURL string            `json:"uploadPageUrl"`
	UploadURL     string            `json:"uploadUrl"`
	Method        string            `json:"method"`
	Headers       map[string]string `json:"headers"`
	Limits        MediaUploadLimits `json:"limits"`
	CreatedAt     time.Time         `json:"createdAt"`
	ExpiresAt     time.Time         `json:"expiresAt"`
}

// MediaUploadDirect is an upload for a file you have: PUT the bytes to UploadURL with Headers and
// x-content-type. [MediaService.Upload] does it for you.
type MediaUploadDirect struct {
	ID        string            `json:"id"`
	Status    string            `json:"status"`
	UploadURL string            `json:"uploadUrl"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Limits    MediaUploadLimits `json:"limits"`
	CreatedAt time.Time         `json:"createdAt"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

// MediaUploadLimits are the files an upload accepts.
type MediaUploadLimits struct {
	MaxFiles     int      `json:"maxFiles"`
	MaxSizeBytes int64    `json:"maxSizeBytes"`
	MimeTypes    []string `json:"mimeTypes"`
}

// MediaUpload is the state of an upload: pending, completed (with Files), failed or expired.
type MediaUpload struct {
	ID          string          `json:"id"`
	Status      string          `json:"status"`
	Files       []UploadedMedia `json:"files"`
	CreatedAt   time.Time       `json:"createdAt"`
	ExpiresAt   time.Time       `json:"expiresAt"`
	CompletedAt *time.Time      `json:"completedAt"`
	Error       *string         `json:"error"`
}

// UploadedMedia is a checked file of an upload.
type UploadedMedia struct {
	URL             string   `json:"url"`
	Type            string   `json:"type"`
	MimeType        string   `json:"mimeType"`
	SizeBytes       int64    `json:"sizeBytes"`
	Width           *int     `json:"width"`
	Height          *int     `json:"height"`
	DurationSeconds *float64 `json:"durationSeconds"`
}

// MediaInput turns the file into a media item for [CreatePostRequest].
func (m UploadedMedia) MediaInput() MediaInput {
	in := MediaInput{URL: m.URL, Type: m.Type, MimeType: m.MimeType, SizeBytes: m.SizeBytes}
	if m.Width != nil {
		in.Width = *m.Width
	}
	if m.Height != nil {
		in.Height = *m.Height
	}
	if m.DurationSeconds != nil {
		in.DurationSeconds = *m.DurationSeconds
	}
	return in
}

// Workspace is the workspace the API key acts in.
type Workspace struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Personal bool              `json:"personal"`
	UserID   string            `json:"userId"`
	Role     string            `json:"role"` // owner, admin, approver, editor or viewer
	Access   WorkspaceAccess   `json:"access"`
	Members  []WorkspaceMember `json:"members"`
	XUnits   map[string]any    `json:"xUnits"`
	// Posts is the posts per 30 days (Free 15), counted when published or scheduled; nil: no limit.
	Posts *QuotaAllowance `json:"posts"`
	// ScheduledPosts is the scheduled posts per 30 days (Free 5), counted when first scheduled or
	// queued; nil: no limit.
	ScheduledPosts *QuotaAllowance `json:"scheduledPosts"`
}

// QuotaAllowance is a 30-day allowance of the workspace's plan: Used of Limit, Left until ResetsAt.
type QuotaAllowance struct {
	Used     int       `json:"used"`
	Limit    int       `json:"limit"`
	Left     int       `json:"left"`
	ResetsAt time.Time `json:"resetsAt"`
}

// WorkspaceAccess is what the API key may do: its scopes, and the platform sets it is limited to
// (nil: all).
type WorkspaceAccess struct {
	Scopes         []string `json:"scopes"`
	PlatformSetIDs []string `json:"platformSetIds"`
}

// WorkspaceMember is a member of a workspace.
type WorkspaceMember struct {
	UserID   string    `json:"userId"`
	Name     *string   `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joinedAt"`
}

// Webhook sends events to URL. Secret is in the answer of [WebhooksService.Create] only.
type Webhook struct {
	ID                  string     `json:"id"`
	URL                 string     `json:"url"`
	Description         *string    `json:"description"`
	Events              []string   `json:"events"`
	Secret              string     `json:"secret,omitempty"`
	SecretPreview       string     `json:"secretPreview"`
	Enabled             bool       `json:"enabled"`
	DisabledReason      *string    `json:"disabledReason"`
	DisabledAt          *time.Time `json:"disabledAt"`
	ConsecutiveFailures int        `json:"consecutiveFailures"`
	LastDeliveryAt      *time.Time `json:"lastDeliveryAt"`
	LastSuccessAt       *time.Time `json:"lastSuccessAt"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

// WebhookList is a page of webhooks.
type WebhookList struct {
	Data       []Webhook  `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// CreateWebhookRequest subscribes an https URL to events, for example post.published, post.failed and
// account.needs_reconnect.
type CreateWebhookRequest struct {
	URL         string   `json:"url"`
	Events      []string `json:"events"`
	Description string   `json:"description,omitempty"`
}

// Deleted is the answer of a delete.
type Deleted struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}
