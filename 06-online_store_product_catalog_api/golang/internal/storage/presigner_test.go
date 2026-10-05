//go:build !integration

package storage

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newTestPresigner signs with made-up credentials. Signing never contacts S3,
// so these tests need no AWS account and no network.
func newTestPresigner() *Presigner {
	client := s3.New(s3.Options{
		Region:      "eu-west-1",
		Credentials: credentials.NewStaticCredentialsProvider("test-key", "test-secret", ""),
	})

	return NewPresigner(client, "test-bucket")
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that an upload URL points at the right bucket and key, lasts an hour,
// and has the content type inside its signature - so S3 refuses an upload sent
// as anything but image/jpeg.
func TestUploadURL(t *testing.T) {
	// Arrange
	p := newTestPresigner()

	// Act
	raw, err := p.UploadURL(context.Background(), ImageKey("prod_001"))

	// Assert
	if err != nil {
		t.Fatalf("UploadURL: %v", err)
	}

	t.Log(raw)

	u, err := url.Parse(raw)

	if err != nil {
		t.Fatalf("not a URL: %v", err)
	}

	if u.Host != "test-bucket.s3.eu-west-1.amazonaws.com" {
		t.Errorf("host = %q, want the bucket's own address", u.Host)
	}

	if u.Path != "/products/prod_001/main.jpg" {
		t.Errorf("path = %q, want /products/prod_001/main.jpg", u.Path)
	}

	query := u.Query()

	if query.Get("X-Amz-Expires") != "3600" {
		t.Errorf("X-Amz-Expires = %q, want 3600 (one hour)", query.Get("X-Amz-Expires"))
	}

	if !strings.Contains(query.Get("X-Amz-SignedHeaders"), "content-type") {
		t.Errorf("X-Amz-SignedHeaders = %q, want content-type among them", query.Get("X-Amz-SignedHeaders"))
	}
}

// ---------------------------------------------------------------------

// Checks that a download URL points at the right bucket and key, and lasts an
// hour.
func TestDownloadURL(t *testing.T) {
	p := newTestPresigner()

	raw, err := p.DownloadURL(context.Background(), ImageKey("prod_001"))

	if err != nil {
		t.Fatalf("DownloadURL: %v", err)
	}

	t.Log(raw)

	u, err := url.Parse(raw)

	if err != nil {
		t.Fatalf("not a URL: %v", err)
	}

	if u.Host != "test-bucket.s3.eu-west-1.amazonaws.com" {
		t.Errorf("host = %q, want the bucket's own address", u.Host)
	}

	if u.Path != "/products/prod_001/main.jpg" {
		t.Errorf("path = %q, want /products/prod_001/main.jpg", u.Path)
	}

	if u.Query().Get("X-Amz-Expires") != "3600" {
		t.Errorf("X-Amz-Expires = %q, want 3600 (one hour)", u.Query().Get("X-Amz-Expires"))
	}
}
