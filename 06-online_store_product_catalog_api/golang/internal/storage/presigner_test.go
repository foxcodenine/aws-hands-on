//go:build unit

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

// Empty credentials make signing fail without contacting AWS.
func newTestPresignerWithoutCredentials() *Presigner {
	client := s3.New(s3.Options{
		Region:      "eu-west-1",
		Credentials: credentials.NewStaticCredentialsProvider("", "", ""),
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

func TestUploadURLSigningFailure(t *testing.T) {
	// Arrange
	p := newTestPresignerWithoutCredentials()

	// Act
	raw, err := p.UploadURL(context.Background(), ImageKey("prod_001"))

	// Assert
	if err == nil {
		t.Fatal("expected a signing error")
	}

	if raw != "" {
		t.Errorf("URL = %q, want empty", raw)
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

// ---------------------------------------------------------------------

func TestDownloadURLSigningFailure(t *testing.T) {
	// Arrange
	p := newTestPresignerWithoutCredentials()

	// Act
	raw, err := p.DownloadURL(context.Background(), ImageKey("prod_001"))

	// Assert
	if err == nil {
		t.Fatal("expected a signing error")
	}

	if raw != "" {
		t.Errorf("URL = %q, want empty", raw)
	}
}

// ---------------------------------------------------------------------

// Checks that ProductIDFromKey finds the id in a product photo's key, and says
// no to every other kind of key.
func TestProductIDFromKey(t *testing.T) {
	cases := []struct {
		key    string
		wantID string
		wantOK bool
	}{
		{"products/prod_001/main.jpg", "prod_001", true},
		{"other/file.txt", "", false},
		{"products/main.jpg", "", false},
		{"products/prod_001/thumb.jpg", "", false},
		{"products/a/b/main.jpg", "", false},
	}

	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			id, ok := ProductIDFromKey(c.key)

			if id != c.wantID || ok != c.wantOK {
				t.Errorf("ProductIDFromKey(%q) = %q, %v; want %q, %v", c.key, id, ok, c.wantID, c.wantOK)
			}
		})
	}
}
