package ampost

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// These tests compare the SDK with the API's OpenAPI document. In the Ampost monorepo the document is
// public-repos/ampost-node/openapi.json, regenerated from the server code on every API change; in the
// mirrored repo it is absent and the tests skip.
const specPath = "../ampost-node/openapi.json"

type schema struct {
	Ref        string             `json:"$ref"`
	Type       any                `json:"type"`
	Properties map[string]*schema `json:"properties"`
	Items      *schema            `json:"items"`
	AllOf      []*schema          `json:"allOf"`
	AnyOf      []*schema          `json:"anyOf"`
	OneOf      []*schema          `json:"oneOf"`
}

type spec struct {
	Paths map[string]map[string]struct {
		OperationID string `json:"operationId"`
		Parameters  []struct {
			In   string `json:"in"`
			Name string `json:"name"`
		} `json:"parameters"`
	} `json:"paths"`
	Components struct {
		Schemas map[string]*schema `json:"schemas"`
	} `json:"components"`
}

func loadSpec(t *testing.T) *spec {
	t.Helper()
	data, err := os.ReadFile(specPath)
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("no " + specPath + " (runs in the Ampost monorepo)")
	}
	if err != nil {
		t.Fatal(err)
	}
	var s spec
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return &s
}

// Every method calls an operation of the API, with the Idempotency-Key exactly where the API takes one.
func TestEveryMethodCallsAnAPIOperation(t *testing.T) {
	s := loadSpec(t)
	f := newFakeAPI(t)
	c := f.client()
	ctx := context.Background()
	calls := map[string]func() error{
		"Platforms.List":   func() error { _, err := c.Platforms.List(ctx, nil); return err },
		"Accounts.List":    func() error { _, err := c.Accounts.List(ctx, nil); return err },
		"Accounts.Get":     func() error { _, err := c.Accounts.Get(ctx, "id1"); return err },
		"Accounts.Connect": func() error { _, err := c.Accounts.Connect(ctx, nil); return err },
		"Accounts.ConnectStatus": func() error {
			_, err := c.Accounts.ConnectStatus(ctx, "id1")
			return err
		},
		"Accounts.Disconnect": func() error { _, err := c.Accounts.Disconnect(ctx, "id1"); return err },
		"Posts.Create":        func() error { _, err := c.Posts.Create(ctx, &CreatePostRequest{}); return err },
		"Posts.Validate":      func() error { _, err := c.Posts.Validate(ctx, &CreatePostRequest{}); return err },
		"Posts.Get":           func() error { _, err := c.Posts.Get(ctx, "id1"); return err },
		"Posts.List":          func() error { _, err := c.Posts.List(ctx, nil); return err },
		"Posts.Publish":       func() error { _, err := c.Posts.Publish(ctx, "id1"); return err },
		"Posts.Update":        func() error { _, err := c.Posts.Update(ctx, "id1", nil); return err },
		"Posts.Retry":         func() error { _, err := c.Posts.Retry(ctx, "id1", nil); return err },
		"Posts.Unpublish":     func() error { _, err := c.Posts.Unpublish(ctx, "id1", nil); return err },
		"Posts.Discard":       func() error { _, err := c.Posts.Discard(ctx, "id1"); return err },
		"Media.UploadCreate":  func() error { _, err := c.Media.UploadCreate(ctx, nil); return err },
		"Media.UploadDirect":  func() error { _, err := c.Media.UploadDirect(ctx, nil); return err },
		"Media.UploadStatus":  func() error { _, err := c.Media.UploadStatus(ctx, "id1"); return err },
		"Workspace.Get":       func() error { _, err := c.Workspace.Get(ctx); return err },
		"Webhooks.List":       func() error { _, err := c.Webhooks.List(ctx, nil); return err },
		"Webhooks.Create":     func() error { _, err := c.Webhooks.Create(ctx, &CreateWebhookRequest{}); return err },
		"Webhooks.Delete":     func() error { _, err := c.Webhooks.Delete(ctx, "id1"); return err },
	}
	type route struct {
		pattern    *regexp.Regexp
		method     string
		id         string
		idempotent bool
	}
	var routes []route
	for path, ops := range s.Paths {
		pattern := regexp.MustCompile("^" + regexp.MustCompile(`\\\{[^}]+\\\}`).ReplaceAllString(regexp.QuoteMeta(path), `[^/]+`) + "$")
		for method, op := range ops {
			idempotent := false
			for _, p := range op.Parameters {
				idempotent = idempotent || (p.In == "header" && p.Name == "Idempotency-Key")
			}
			routes = append(routes, route{pattern, strings.ToUpper(method), op.OperationID, idempotent})
		}
	}
	names := make([]string, 0, len(calls))
	for name := range calls {
		names = append(names, name)
	}
	sort.Strings(names)
	used := map[string]string{}
	for _, name := range names {
		if err := calls[name](); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		req := f.last()
		var match *route
		for i := range routes {
			if routes[i].method == req.Method && routes[i].pattern.MatchString(req.Path) {
				match = &routes[i]
			}
		}
		if match == nil {
			t.Errorf("%s sends %s %s, which the API does not have", name, req.Method, req.Path)
			continue
		}
		if prev, ok := used[match.id]; ok {
			t.Errorf("%s and %s both call %s", prev, name, match.id)
		}
		used[match.id] = name
		if sent := req.Header.Get("Idempotency-Key") != ""; sent != match.idempotent {
			t.Errorf("%s (%s): sends Idempotency-Key %v, the API takes one: %v", name, match.id, sent, match.idempotent)
		}
	}
}

// Deprecated methods kept after an operation rename send the same request as their replacement.
func TestDeprecatedPostsDeleteSendsTheDiscardRequest(t *testing.T) {
	f := newFakeAPI(t)
	c := f.client()
	ctx := context.Background()
	if _, err := c.Posts.Discard(ctx, "id1"); err != nil {
		t.Fatal(err)
	}
	discard := f.last()
	if _, err := c.Posts.Delete(ctx, "id1"); err != nil {
		t.Fatal(err)
	}
	del := f.last()
	if discard.Method != del.Method || discard.Path != del.Path || del.Method != "DELETE" || del.Path != "/api/posts/id1" {
		t.Errorf("Delete sends %s %s, Discard sends %s %s", del.Method, del.Path, discard.Method, discard.Path)
	}
}

// The Go types have the API's field names: every json field exists in the schema, and response types
// (and request bodies) have every field of their schema.
func TestTypesMatchSchemas(t *testing.T) {
	s := loadSpec(t)
	types := map[string]any{
		"Pagination":               Pagination{},
		"Platform":                 Platform{},
		"PlatformList":             PlatformList{},
		"Account":                  Account{},
		"AccountHealth":            AccountHealth{},
		"AccountList":              AccountList{},
		"DisconnectedAccount":      DisconnectedAccount{},
		"ConnectAccountRequest":    ConnectAccountRequest{},
		"ConnectRequestCreated":    ConnectRequestCreated{},
		"ConnectRequest":           ConnectRequest{},
		"PostTargetInput":          PostTargetInput{},
		"MediaInput":               MediaInput{},
		"ThreadItemInput":          ThreadItemInput{},
		"CreatePostRequest":        CreatePostRequest{},
		"UpdatePostRequest":        UpdatePostRequest{},
		"Post":                     Post{},
		"PostTarget":               PostTarget{},
		"Media":                    Media{},
		"PlatformPost":             PlatformPost{},
		"CreatedPost":              CreatedPost{},
		"PostList":                 PostList{},
		"PostValidation":           PostValidation{},
		"PostValidationTarget":     PostValidationTarget{},
		"ValidationIssue":          ValidationIssue{},
		"CreateMediaUploadRequest": CreateMediaUploadRequest{},
		"MediaUploadCreated":       MediaUploadCreated{},
		"MediaUploadDirect":        MediaUploadDirect{},
		"MediaUploadLimits":        MediaUploadLimits{},
		"MediaUpload":              MediaUpload{},
		"UploadedMedia":            UploadedMedia{},
		"Workspace":                Workspace{},
		"WorkspaceMember":          WorkspaceMember{},
		"QuotaAllowance":           QuotaAllowance{},
		"Webhook":                  Webhook{},
		"WebhookList":              WebhookList{},
		"CreateWebhookRequest":     CreateWebhookRequest{},
		"Deleted":                  Deleted{},
	}
	for name, value := range types {
		sch, ok := s.Components.Schemas[name]
		if !ok {
			t.Errorf("the API has no schema %s", name)
			continue
		}
		checkStruct(t, s, name, reflect.TypeOf(value), sch, true)
	}
}

// resolve follows $ref and unwraps allOf/anyOf/oneOf (nullable unions) and arrays to an object schema.
func resolve(s *spec, sch *schema) *schema {
	for sch != nil {
		switch {
		case sch.Ref != "":
			sch = s.Components.Schemas[strings.TrimPrefix(sch.Ref, "#/components/schemas/")]
		case sch.Items != nil:
			sch = sch.Items
		case len(sch.Properties) > 0:
			return sch
		case len(sch.AllOf)+len(sch.AnyOf)+len(sch.OneOf) > 0:
			var next *schema
			for _, part := range append(append(append([]*schema{}, sch.AllOf...), sch.AnyOf...), sch.OneOf...) {
				if r := resolve(s, part); r != nil {
					next = r
					break
				}
			}
			return next
		default:
			return nil
		}
	}
	return nil
}

func jsonFields(typ reflect.Type) map[string]reflect.StructField {
	fields := map[string]reflect.StructField{}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Anonymous {
			for name, f := range jsonFields(field.Type) {
				fields[name] = f
			}
			continue
		}
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			fields[name] = field
		}
	}
	return fields
}

func checkStruct(t *testing.T, s *spec, where string, typ reflect.Type, sch *schema, complete bool) {
	t.Helper()
	obj := resolve(s, sch)
	if obj == nil {
		t.Errorf("%s: the schema is not an object", where)
		return
	}
	fields := jsonFields(typ)
	for name, field := range fields {
		prop, ok := obj.Properties[name]
		if !ok {
			t.Errorf("%s.%s: the API has no field %q", where, field.Name, name)
			continue
		}
		inner := field.Type
		for inner.Kind() == reflect.Pointer || inner.Kind() == reflect.Slice {
			inner = inner.Elem()
		}
		if inner.Kind() == reflect.Struct && inner.PkgPath() == typ.PkgPath() && inner.Name() != "Time" {
			checkStruct(t, s, where+"."+field.Name, inner, prop, false)
		}
	}
	if complete {
		for name := range obj.Properties {
			if _, ok := fields[name]; !ok {
				t.Errorf("%s: misses the API's field %q", where, name)
			}
		}
	}
}
