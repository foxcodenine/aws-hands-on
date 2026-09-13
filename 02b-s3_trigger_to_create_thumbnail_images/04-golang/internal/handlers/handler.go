package handlers

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log/slog"
	"net/url"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"golang.org/x/image/draw"
)

// S3API is the subset of the S3 client this handler actually uses.
// Depending on this interface (instead of the concrete *s3.Client) lets
// tests pass in a fake. The real *s3.Client satisfies it automatically.
type S3API interface {
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

// ThumbnailHandler resizes images uploaded to S3 and writes the result to a
// paired "<bucket>-resized" bucket.
type ThumbnailHandler struct {
	Client S3API
}

// NewThumbnailHandler creates a new handler instance.
func NewThumbnailHandler(client S3API) ThumbnailHandler {
	return ThumbnailHandler{Client: client}
}

// -----------------------------------------------------------------------------

func (h *ThumbnailHandler) Handle(ctx context.Context, s3Event events.S3Event) error {

	// Step 1. Read the bucket and key off the S3 event.

	record := s3Event.Records[0]
	bucket := record.S3.Bucket.Name

	key, err := url.QueryUnescape(record.S3.Object.Key)

	if err != nil {
		return fmt.Errorf("failed to decode key %s: %w", record.S3.Object.Key, err)
	}

	slog.Info("resizing", "bucket", bucket, "key", key)

	// Step 2. Download the image.

	input := s3.GetObjectInput{
		Key:    &key,
		Bucket: &bucket,
	}

	output, err := h.Client.GetObject(ctx, &input)

	if err != nil {
		return fmt.Errorf("failed to download %s/%s: %w", bucket, key, err)
	}

	defer output.Body.Close()

	// Step 3. Decode the image.

	img, format, err := image.Decode(output.Body)

	if err != nil {
		return fmt.Errorf("failed to decode image %s/%s: %w", bucket, key, err)
	}

	if format != "jpeg" && format != "png" {
		return fmt.Errorf("unsupported image format %q for %s/%s", format, bucket, key)
	}

	// Step 4. Resize it.

	const targetWidth = 200

	origBounds := img.Bounds()
	origWidth := origBounds.Dx()
	origHeight := origBounds.Dy()

	// Same width Node used. Scale the height by the same ratio, so the
	// thumbnail keeps the original's proportions instead of getting squashed.
	targetHeight := origHeight * targetWidth / origWidth

	// The rectangle describing the thumbnail's size: (0,0) to (targetWidth, targetHeight).
	canvasBounds := image.Rect(0, 0, targetWidth, targetHeight)

	// A blank canvas of that size, allocated but empty — nothing drawn on it yet.
	dst := image.NewRGBA(canvasBounds)

	// Draw img onto dst, shrinking it to fit:
	draw.CatmullRom.Scale(
		dst,          // draw onto: the blank canvas
		dst.Bounds(), // draw onto this whole area
		img,          // draw from: the downloaded image
		origBounds,   // draw from this whole area
		draw.Over,    // blend mode: draw normally, no transparency to blend
		nil,          // extra options: none
	)

	// Step 5. Upload the result.

	// Encode dst back into bytes, using the same format it was decoded from.
	var buf bytes.Buffer

	if format == "jpeg" {
		err = jpeg.Encode(&buf, dst, nil)
	} else {
		err = png.Encode(&buf, dst)
	}

	if err != nil {
		return fmt.Errorf("failed to encode resized image %s/%s: %w", bucket, key, err)
	}

	// Same naming the Python and Node versions used, so it lands in the
	// same "-resized" bucket regardless of which version wrote it.
	dstBucket := bucket + "-resized"
	dstKey := "resized-" + key

	_, err = h.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &dstBucket,
		Key:    &dstKey,
		Body:   bytes.NewReader(buf.Bytes()),
	})

	if err != nil {
		return fmt.Errorf("failed to upload %s/%s: %w", dstBucket, dstKey, err)
	}

	slog.Info("uploaded", "bucket", dstBucket, "key", dstKey)

	return nil
}
