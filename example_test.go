package ampost_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ampost-io/ampost-go"
)

func Example() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	post, err := client.Posts.Create(context.Background(), &ampost.CreatePostRequest{
		Text:       "Hello from the Ampost API",
		Targets:    []ampost.PostTargetInput{{Platforms: []string{"bluesky", "threads"}}},
		PublishNow: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range post.PlatformPosts {
		fmt.Println(p.Platform, p.Status)
	}
}

func ExamplePostsService_Create_scheduled() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	post, err := client.Posts.Create(context.Background(), &ampost.CreatePostRequest{
		Text:         "See you at the launch",
		Targets:      []ampost.PostTargetInput{{Platforms: []string{"instagram", "facebook", "twitter"}}},
		Media:        []ampost.MediaInput{{URL: "https://example.com/launch.jpg", Type: "image"}},
		ScheduledFor: &at,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(post.ID, post.Status) // scheduled
}

func ExamplePostsService_Create_tikTok() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))
	ctx := context.Background()

	video, err := client.Media.UploadFile(ctx, "launch.mp4")
	if err != nil {
		log.Fatal(err)
	}
	// TikTok Direct Post: the user picks the privacy level (from the account's
	// platformMetadata.privacyLevelOptions) and agrees to TikTok's Music Usage Confirmation.
	post, err := client.Posts.Create(ctx, &ampost.CreatePostRequest{
		Text:    "Behind the scenes of our launch",
		Targets: []ampost.PostTargetInput{{Platforms: []string{"tiktok"}}},
		Media:   []ampost.MediaInput{video.MediaInput()},
		Options: ampost.PostOptions{
			"tiktok": {"privacyLevel": "PUBLIC_TO_EVERYONE", "consent": true},
		},
		PublishNow: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(post.Status)
}

func ExamplePostsService_Validate() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	result, err := client.Posts.Validate(context.Background(), &ampost.CreatePostRequest{
		Text:    "A post for every network",
		Targets: []ampost.PostTargetInput{{Platforms: []string{"bluesky", "twitter"}}},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, issue := range result.Errors {
		fmt.Println(issue.Code, issue.Message)
	}
}

func ExampleAPIError() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	_, err := client.Posts.Get(context.Background(), "00000000-0000-0000-0000-000000000000")
	var apiErr *ampost.APIError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.StatusCode, apiErr.Code) // 404 POST_NOT_FOUND
		fmt.Println("quote to support:", apiErr.RequestID)
	}
}

func ExampleWithIdempotencyKey() {
	client := ampost.NewClient(os.Getenv("AMPOST_API_KEY"))

	// The same key returns the first result for 24 hours: a cron job that restarts never posts twice.
	_, err := client.Posts.Create(context.Background(), &ampost.CreatePostRequest{
		Text:       "v1.4.0 is out",
		Targets:    []ampost.PostTargetInput{{Platforms: []string{"bluesky"}}},
		PublishNow: true,
	}, ampost.WithIdempotencyKey("release-v1.4.0"))
	if err != nil {
		log.Fatal(err)
	}
}
