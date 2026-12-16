package ampost

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MediaService uploads images and videos for posts. Scope: media:write.
type MediaService struct{ client *Client }

var mimeTypes = map[string]string{
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"webp": "image/webp",
	"gif":  "image/gif",
	"mp4":  "video/mp4",
	"m4v":  "video/mp4",
	"mov":  "video/quicktime",
	"webm": "video/webm",
}

const (
	uploadPollInterval = 2 * time.Second
	uploadWaitTimeout  = 2 * time.Minute
)

// UploadCreate creates an upload with a page where a user uploads files from their device: show
// UploadPageURL, then call [MediaService.WaitForUpload]. POST /api/media/uploads.
func (s *MediaService) UploadCreate(ctx context.Context, req *CreateMediaUploadRequest, opts ...RequestOption) (*MediaUploadCreated, error) {
	if req == nil {
		req = &CreateMediaUploadRequest{}
	}
	out := new(MediaUploadCreated)
	op := operation{method: http.MethodPost, path: "/api/media/uploads", body: req}
	return out, s.client.do(ctx, op, out, opts)
}

// UploadDirect creates an upload for a file you have, with no upload page: PUT the bytes to UploadURL
// yourself, or use [MediaService.Upload]. POST /api/media/uploads/direct.
func (s *MediaService) UploadDirect(ctx context.Context, req *CreateMediaUploadRequest, opts ...RequestOption) (*MediaUploadDirect, error) {
	if req == nil {
		req = &CreateMediaUploadRequest{}
	}
	out := new(MediaUploadDirect)
	op := operation{method: http.MethodPost, path: "/api/media/uploads/direct", body: req}
	return out, s.client.do(ctx, op, out, opts)
}

// UploadStatus reads an upload: pending, completed with its files, failed or expired.
// GET /api/media/uploads/{uploadId}.
func (s *MediaService) UploadStatus(ctx context.Context, uploadID string, opts ...RequestOption) (*MediaUpload, error) {
	out := new(MediaUpload)
	op := operation{method: http.MethodGet, path: "/api/media/uploads/" + url.PathEscape(uploadID)}
	return out, s.client.do(ctx, op, out, opts)
}

// UploadFile uploads the image or video at path; see [MediaService.Upload].
func (s *MediaService) UploadFile(ctx context.Context, path string, opts ...RequestOption) (*UploadedMedia, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ampost: %w", err)
	}
	defer f.Close()
	return s.Upload(ctx, f, filepath.Base(path), "", opts...)
}

// Upload uploads one image or video and returns it once Ampost has checked it. Pass
// file.MediaInput() in [CreatePostRequest].Media:
//
//	video, err := client.Media.UploadFile(ctx, "launch.mp4")
//	// ...
//	post, err := client.Posts.Create(ctx, &ampost.CreatePostRequest{
//		Text:    "We launched",
//		Media:   []ampost.MediaInput{video.MediaInput()},
//		Targets: []ampost.PostTargetInput{{Platforms: []string{"youtube", "tiktok"}}},
//	})
//
// Steps: [MediaService.UploadDirect], a PUT of the bytes to the returned UploadURL (straight to
// storage; your API key is not sent there), then [MediaService.WaitForUpload]. contentType is the MIME
// type, for example video/mp4; empty guesses it from fileName. The PUT has no timeout of its own: bound
// it with ctx.
func (s *MediaService) Upload(ctx context.Context, r io.Reader, fileName, contentType string, opts ...RequestOption) (*UploadedMedia, error) {
	if fileName == "" {
		fileName = "file"
	}
	if contentType == "" {
		contentType = mimeTypes[strings.TrimPrefix(strings.ToLower(filepath.Ext(fileName)), ".")]
		if contentType == "" {
			return nil, fmt.Errorf("ampost: cannot tell the MIME type of %q: pass contentType", fileName)
		}
	}
	body, size, err := sizedBody(r)
	if err != nil {
		return nil, err
	}

	created, err := s.UploadDirect(ctx, &CreateMediaUploadRequest{FileName: fileName}, opts...)
	if err != nil {
		return nil, err
	}
	method := created.Method
	if method == "" {
		method = http.MethodPut
	}
	req, err := http.NewRequestWithContext(ctx, method, created.UploadURL, body)
	if err != nil {
		return nil, fmt.Errorf("ampost: %w", err)
	}
	req.ContentLength = size
	for name, value := range created.Headers {
		req.Header.Set(name, value)
	}
	req.Header.Set("x-content-type", contentType)
	// The client's transport, without its per-request timeout: a large video takes a while.
	res, err := (&http.Client{Transport: s.client.httpClient.Transport}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("ampost: upload to storage: %w", err)
	}
	text, _ := io.ReadAll(io.LimitReader(res.Body, 300))
	res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, &MediaUploadError{
			Reason:   "upload_rejected",
			UploadID: created.ID,
			Message:  strings.TrimSpace(fmt.Sprintf("storage refused the file: HTTP %d %s", res.StatusCode, text)),
		}
	}

	upload, err := s.WaitForUpload(ctx, created.ID, opts...)
	if err != nil {
		return nil, err
	}
	if len(upload.Files) == 0 {
		return nil, &MediaUploadError{Reason: "failed", UploadID: created.ID, Message: "the upload completed without a file"}
	}
	return &upload.Files[0], nil
}

// WaitForUpload polls an upload every 2 seconds until it is completed and returns it. It returns a
// [*MediaUploadError] when the upload failed or expired, or is still pending after 2 minutes (or when
// ctx ends). Use it after showing UploadPageURL to a user.
func (s *MediaService) WaitForUpload(ctx context.Context, uploadID string, opts ...RequestOption) (*MediaUpload, error) {
	deadline := time.Now().Add(uploadWaitTimeout)
	for {
		upload, err := s.UploadStatus(ctx, uploadID, opts...)
		if err != nil {
			return nil, err
		}
		switch upload.Status {
		case "completed":
			return upload, nil
		case "failed":
			message := "the file was refused"
			if upload.Error != nil {
				message = *upload.Error
			}
			return nil, &MediaUploadError{Reason: "failed", UploadID: uploadID, Message: "the upload failed: " + message}
		case "expired":
			return nil, &MediaUploadError{Reason: "expired", UploadID: uploadID, Message: "the upload expired before a file arrived; create a new one"}
		}
		if time.Now().Add(uploadPollInterval).After(deadline) {
			return nil, &MediaUploadError{Reason: "timeout", UploadID: uploadID, Message: "the upload is still being processed; check it later with UploadStatus"}
		}
		if err := s.client.sleep(ctx, uploadPollInterval); err != nil {
			return nil, err
		}
	}
}

// sizedBody returns a body with a known length: storage refuses chunked uploads. Files are streamed;
// other readers are read into memory.
func sizedBody(r io.Reader) (io.Reader, int64, error) {
	if f, ok := r.(*os.File); ok {
		info, err := f.Stat()
		if err == nil && info.Mode().IsRegular() {
			offset, err := f.Seek(0, io.SeekCurrent)
			if err == nil {
				return f, info.Size() - offset, nil
			}
		}
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, 0, fmt.Errorf("ampost: read file: %w", err)
	}
	return bytes.NewReader(data), int64(len(data)), nil
}
