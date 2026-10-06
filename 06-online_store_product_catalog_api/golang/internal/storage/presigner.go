// Package storage hands out presigned URLs for the product photos in S3. The
// photos never pass through Lambda: the client uploads and downloads them
// straight from S3, with a link signed here.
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

// URLExpiry is how long a presigned URL works, as the course has it.
const URLExpiry = time.Hour

// ImageContentType is the only type an upload URL accepts. It's part of the
// signature, so S3 refuses an upload sent as anything else. Exported so the
// upload-url answer can tell the client which Content-Type to send.
const ImageContentType = "image/jpeg"

// ---------------------------------------------------------------------

// Presigner makes signed links for the photos bucket. Whoever has a link can
// upload or download one photo, without needing AWS credentials of their own.
//
// Making a link never talks to S3, so it's fast, and it works even for a photo
// that isn't uploaded yet.
type Presigner struct {
	client *s3.PresignClient // makes signed links; never calls S3
	bucket string            // the photos bucket's name
}

// ---------------------------------------------------------------------

// NewPresigner makes a Presigner for one bucket, from a normal S3 client.
func NewPresigner(client *s3.Client, bucket string) *Presigner {
	return &Presigner{
		client: s3.NewPresignClient(client),
		bucket: bucket,
	}
}

// ---------------------------------------------------------------------

// ImageKey is a small helper: it gives the path of a product's photo in the
// bucket, e.g. "products/prod_001/main.jpg". The upload-url handler uses it to
// decide where a new photo goes.
//
// The path is built only here, so it's never typed twice. Terraform's
// lifecycle rule and S3 trigger expect this same "products/…" shape.
func ImageKey(productID string) string {
	return "products/" + productID + "/main.jpg"
}

// ---------------------------------------------------------------------

// ProductIDFromKey is a small helper: it takes a photo's path in the bucket and
// gives back the product id in it, e.g. "products/prod_001/main.jpg" gives
// "prod_001". It's ImageKey in reverse.
//
// Why it's needed: when a photo lands, S3 tells the process_image Lambda only
// the photo's path. This finds which product the photo belongs to, so the
// Lambda can save the photo on that product.
//
// The bool is false when the path isn't a product photo (e.g. "other/file.txt"),
// so the Lambda knows to skip it.
func ProductIDFromKey(key string) (string, bool) {

	// Step 1: cut "products/" off the start. found is false if it wasn't there.
	rest, found := strings.CutPrefix(key, "products/")

	if !found {
		return "", false
	}

	// Step 2: cut "/main.jpg" off the end. What's left is the id - one part,
	// not empty, with no "/" inside.
	id, found := strings.CutSuffix(rest, "/main.jpg")

	if !found || id == "" || strings.Contains(id, "/") {
		return "", false
	}

	return id, true
}

// ---------------------------------------------------------------------

// UploadURL signs a PUT for key: whoever holds the URL can upload one JPEG to
// that key, and nothing else, for an hour.
func (p *Presigner) UploadURL(ctx context.Context, key string) (string, error) {
	input := &s3.PutObjectInput{
		Bucket:      aws.String(p.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(ImageContentType),
	}

	req, err := p.client.PresignPutObject(ctx, input, s3.WithPresignExpires(URLExpiry), keepContentType)

	if err != nil {
		return "", fmt.Errorf("sign upload url for %s: %w", key, err)
	}

	return req.URL, nil
}

// ---------------------------------------------------------------------

// keepContentType makes sure an upload link only accepts JPEGs.
//
// The problem: when the Go SDK makes a signed link, it drops the Content-Type
// header, so the link would accept any file type.
//
// The fix: the SDK builds each request in stages, one after another. This adds
// one extra stage, setContentType below, that puts the header back just before
// the link is signed. UploadURL passes it to PresignPutObject.
//
// The three functions work as a chain:
// keepContentType -> addContentTypeStage -> setContentType.
func keepContentType(o *s3.PresignOptions) {

	// Ask the SDK to run addContentTypeStage when it builds this link.
	o.ClientOptions = append(o.ClientOptions, func(opts *s3.Options) {
		opts.APIOptions = append(opts.APIOptions, addContentTypeStage)
	})
}

// ---------------------------------------------------------------------

// addContentTypeStage adds setContentType to the SDK's list of stages.
// stack is that list; the SDK hands it over so we can add to it.
func addContentTypeStage(stack *middleware.Stack) error {

	// Turn setContentType into a stage. The name is only a label.
	stage := middleware.BuildMiddlewareFunc("KeepContentType", setContentType)

	// Put it last, so it runs after the SDK's own stage that drops the header.
	return stack.Build.Add(stage, middleware.After)
}

// ---------------------------------------------------------------------

// setContentType is the extra stage itself: it sets the Content-Type header
// back to image/jpeg. Its long signature is just the shape every stage must
// have; only the request in `in` and the `next` stage matter here.
func setContentType(ctx context.Context, in middleware.BuildInput, next middleware.BuildHandler) (middleware.BuildOutput, middleware.Metadata, error) {

	// The request arrives as a general type; check it's an HTTP request first.
	req, ok := in.Request.(*smithyhttp.Request)

	// Put the header back.
	if ok {
		req.Header.Set("Content-Type", ImageContentType)
	}

	// Pass the request on to the next stage, which ends with signing the link.
	return next.HandleBuild(ctx, in)
}

// ---------------------------------------------------------------------

// DownloadURL signs a GET for key: whoever holds the URL can download that one
// photo, for an hour.
func (p *Presigner) DownloadURL(ctx context.Context, key string) (string, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}

	req, err := p.client.PresignGetObject(ctx, input, s3.WithPresignExpires(URLExpiry))

	if err != nil {
		return "", fmt.Errorf("sign download url for %s: %w", key, err)
	}

	return req.URL, nil
}
