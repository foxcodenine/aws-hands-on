// Package storage creates temporary links to upload and download product photos.
// The photos go directly between the client and S3, without passing through Lambda.
package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// URLLifetime is how long an upload or download link lasts.
const URLLifetime = time.Hour

// ImageContentType is the Content-Type header required when uploading a photo.
// The client must send image/jpeg, or S3 rejects the upload.
const ImageContentType = "image/jpeg"

// ---------------------------------------------------------------------

// Presigner creates temporary upload and download links for one S3 bucket.
// Anyone with a link can use it without their own AWS credentials.
// Creating a link does not contact S3 or check whether the photo exists.
type Presigner struct {
	client *s3.PresignClient // creates the links
	bucket string            // the photos bucket's name
}

// ---------------------------------------------------------------------

// NewPresigner sets up a Presigner using an S3 client and a bucket name.
func NewPresigner(client *s3.Client, bucket string) *Presigner {
	return &Presigner{
		client: s3.NewPresignClient(client),
		bucket: bucket,
	}
}

// ---------------------------------------------------------------------

// ImageKey builds the S3 path for a product's photo.
// Example: "prod_001" becomes "products/prod_001/main.jpg".
func ImageKey(productID string) string {
	return "products/" + productID + "/main.jpg"
}

// ---------------------------------------------------------------------

// ProductIDFromKey gets the product ID from a photo's S3 path.
// Example: "products/prod_001/main.jpg" gives "prod_001", true.
// An invalid path gives "", false, so process_image can skip it.
func ProductIDFromKey(key string) (string, bool) {

	// Step 1: remove "products/" from the start.
	rest, found := strings.CutPrefix(key, "products/")

	if !found {
		return "", false
	}

	// Step 2: remove "/main.jpg" from the end.
	id, found := strings.CutSuffix(rest, "/main.jpg")

	// Reject a missing ending, an empty ID, or an ID containing "/".
	if !found || id == "" || strings.Contains(id, "/") {
		return "", false
	}

	return id, true
}

// ---------------------------------------------------------------------

// UploadURL creates a temporary upload link for the given S3 path (key).
// The client uploads using HTTP PUT with Content-Type: image/jpeg.
func (p *Presigner) UploadURL(ctx context.Context, key string) (string, error) {

	// Step 1: set the bucket, photo path and required content type.
	input := &s3.PutObjectInput{
		Bucket:      aws.String(p.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(ImageContentType),
	}

	// Step 2: include Content-Type in the link's signature.
	// The SDK normally removes it, so add our step to put it back.
	contentTypeOption := s3.WithAPIOptions(addContentTypeStage)
	presignOption := s3.WithPresignClientFromClientOptions(contentTypeOption)

	// Step 3: create the upload link with an expiry time.
	req, err := p.client.PresignPutObject(
		ctx,
		input,
		s3.WithPresignExpires(URLLifetime),
		presignOption,
	)

	if err != nil {
		return "", fmt.Errorf("sign upload url for %s: %w", key, err)
	}

	return req.URL, nil
}

// ---------------------------------------------------------------------

// DownloadURL creates a temporary download link for the given S3 path (key).
// The client downloads the photo using HTTP GET.
func (p *Presigner) DownloadURL(ctx context.Context, key string) (string, error) {

	// Step 1: set the bucket and photo path.
	input := &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}

	// Step 2: create the download link with an expiry time.
	req, err := p.client.PresignGetObject(ctx, input, s3.WithPresignExpires(URLLifetime))

	if err != nil {
		return "", fmt.Errorf("sign download url for %s: %w", key, err)
	}

	return req.URL, nil
}

// ---------------------------------------------------------------------

// addContentTypeStage adds our Content-Type step to the SDK's request setup.
func addContentTypeStage(stack *middleware.Stack) error {

	// Step 1: turn setContentType into an SDK step named KeepContentType.
	stage := middleware.BuildMiddlewareFunc("KeepContentType", setContentType)

	// Step 2: put it last, so it runs after the SDK removes the header.
	return stack.Build.Add(stage, middleware.After)
}

// ---------------------------------------------------------------------

// setContentType puts Content-Type: image/jpeg back on the request
// before the SDK signs the upload link.
func setContentType(ctx context.Context, in middleware.BuildInput, next middleware.BuildHandler) (middleware.BuildOutput, middleware.Metadata, error) {

	// Step 1: check that we have an HTTP request.
	req, ok := in.Request.(*smithyhttp.Request)

	// Step 2: set its Content-Type to image/jpeg.
	if ok {
		req.Header.Set("Content-Type", ImageContentType)
	}

	// Step 3: let the SDK continue preparing the request.
	return next.HandleBuild(ctx, in)
}
