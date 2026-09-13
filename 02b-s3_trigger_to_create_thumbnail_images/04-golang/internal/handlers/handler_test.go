package handlers

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// fakeS3 implements S3API. Each method just calls the func field the test
// sets, so every test controls exactly the calls it cares about.
type fakeS3 struct {
	getObject func(*s3.GetObjectInput) (*s3.GetObjectOutput, error)
	putObject func(*s3.PutObjectInput) (*s3.PutObjectOutput, error)
}

func (f *fakeS3) GetObject(_ context.Context, in *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	return f.getObject(in)
}

func (f *fakeS3) PutObject(_ context.Context, in *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	return f.putObject(in)
}

// testEvent builds the same shape a real S3 upload sends, using just the two
// fields Handle actually reads.
func testEvent(bucket, key string) events.S3Event {
	return events.S3Event{
		Records: []events.S3EventRecord{
			{
				S3: events.S3Entity{
					Bucket: events.S3Bucket{Name: bucket},
					Object: events.S3Object{Key: key},
				},
			},
		},
	}
}

// testPNG returns a tiny but real PNG, so GetObject has actual image bytes
// to hand back to Decode.
func testPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.White)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to build test PNG: %v", err)
	}

	return buf.Bytes()
}

func TestHandle_Success(t *testing.T) {
	// Captures whatever PutObject gets called with, so it can be checked below.
	var uploaded *s3.PutObjectInput

	// GetObject hands back a real test PNG; PutObject just records its input.
	fake := &fakeS3{
		getObject: func(*s3.GetObjectInput) (*s3.GetObjectOutput, error) {
			return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(testPNG(t)))}, nil
		},
		putObject: func(in *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
			uploaded = in
			return &s3.PutObjectOutput{}, nil
		},
	}

	// Run the handler with the fake standing in for the real S3 client.
	h := NewThumbnailHandler(fake)
	err := h.Handle(context.Background(), testEvent("my-bucket", "photo.png"))

	// It should succeed...
	if err != nil {
		t.Fatalf("Handle returned an error: %v", err)
	}

	// ...and have uploaded something...
	if uploaded == nil {
		t.Fatal("expected PutObject to be called, it wasn't")
	}

	// ...to the right bucket...
	if got := *uploaded.Bucket; got != "my-bucket-resized" {
		t.Errorf("uploaded to bucket %q, want %q", got, "my-bucket-resized")
	}

	// ...with the right key.
	if got := *uploaded.Key; got != "resized-photo.png" {
		t.Errorf("uploaded with key %q, want %q", got, "resized-photo.png")
	}
}

func TestHandle_DownloadError(t *testing.T) {
	// GetObject fails, as if the download itself failed. PutObject should
	// never be reached - calling it at all fails the test immediately.
	fake := &fakeS3{
		getObject: func(*s3.GetObjectInput) (*s3.GetObjectOutput, error) {
			return nil, errors.New("boom")
		},
		putObject: func(*s3.PutObjectInput) (*s3.PutObjectOutput, error) {
			t.Fatal("PutObject should not be called when the download fails")
			return nil, nil
		},
	}

	// Run the handler; the download error should stop it before it uploads anything.
	h := NewThumbnailHandler(fake)
	err := h.Handle(context.Background(), testEvent("my-bucket", "photo.png"))

	// Handle should surface that error, not swallow it.
	if err == nil {
		t.Fatal("expected an error when GetObject fails, got nil")
	}
}

func TestHandle_UnsupportedFormat(t *testing.T) {
	// A GIF decodes fine (image/gif is imported below, which registers it),
	// but it's not one of the two formats the format check after Step 3
	// accepts. Garbage bytes wouldn't test that check - they'd just fail to
	// decode at all, one step earlier.
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))

	// Encode it into real GIF bytes for GetObject to hand back.
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		t.Fatalf("failed to build test GIF: %v", err)
	}

	// GetObject returns the GIF; PutObject should never be reached.
	fake := &fakeS3{
		getObject: func(*s3.GetObjectInput) (*s3.GetObjectOutput, error) {
			return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(buf.Bytes()))}, nil
		},
		putObject: func(*s3.PutObjectInput) (*s3.PutObjectOutput, error) {
			t.Fatal("PutObject should not be called for an unsupported format")
			return nil, nil
		},
	}

	// Run the handler; the format check should reject the GIF before resizing.
	h := NewThumbnailHandler(fake)
	err := h.Handle(context.Background(), testEvent("my-bucket", "photo.gif"))

	// Handle should return an error instead of continuing.
	if err == nil {
		t.Fatal("expected an error for an unsupported image format, got nil")
	}
}
