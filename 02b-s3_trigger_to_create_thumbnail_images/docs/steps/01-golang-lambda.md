# Step 1: Write the Go Lambda in `04-golang`

Same job as the Python and Node versions: read the S3 event, download the
image, shrink it, upload it to the `-resized` bucket. This step is source code
only — no Terraform, no deploying yet. That's `05-terraform`, next.

This is not from an official AWS tutorial like the Python/Node versions were —
there's no Go sample to paste in. You're writing this one yourself. Below is
the shape of it, not the code.

## Why Go skips a whole category of pain

Python needed Pillow packaged separately and matched to the exact runtime
Python version. Node needed `sharp`'s compiled binary matched to the exact CPU
architecture. Go has no equivalent step: whatever image library you use
compiles straight into the one `bootstrap` binary. Nothing to package
alongside your code, nothing to match to the function's settings afterwards.

## 1. Set up the module

```bash
cd 04-golang
go mod init aws-hands-on/02b-thumbnail
```

## 2. Add the three dependencies you need

```bash
go get github.com/aws/aws-lambda-go/lambda
go get github.com/aws/aws-lambda-go/events
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/s3
go get golang.org/x/image/draw
```

- `aws-lambda-go/lambda` + `.../events` — the Lambda runtime itself, and
  `events.S3Event`, a ready-made Go struct matching the same JSON shape you've
  already seen in `test.json` and in the Python/Node handlers.
- `aws-sdk-go-v2/service/s3` — download the original, upload the resized copy.
- `golang.org/x/image/draw` — resizing. It's not in the standard library, but
  it's maintained by the Go team, not a random third party — the closest
  thing Go has to "built in" for this. (`github.com/disintegration/imaging`
  is a popular alternative with a simpler API, if you'd rather use that.)

## 3. The handler shape

`aws-lambda-go` expects a function matching this signature — this part isn't
a design choice, it's what `lambda.Start()` requires:

```go
func handler(ctx context.Context, s3Event events.S3Event) error {
    // ...
}

func main() {
    lambda.Start(handler)
}
```

Compare that to Python's `def lambda_handler(event, context):` and Node's
`export const handler = async (event, context) => {` — same job, and this
time the event's shape is a real Go type instead of an untyped `dict`/object,
so your editor will autocomplete `s3Event.Records[0].S3.Bucket.Name` for you.

## 4. What the handler needs to do, in order

Same four steps as the Python and Node versions — write them as Go:

1. **Read the bucket and key** off `s3Event.Records[0].S3`. The key comes
   URL-encoded, same as in the other two versions — decode it.
2. **Download the image** with `s3.Client.GetObject`. It comes back as a
   stream (`io.ReadCloser`) — decode it into a Go `image.Image` with
   `image/jpeg` or `image/png`'s `Decode`, matching the file's type.
3. **Resize it** with `draw.CatmullRom.Scale(...)` (or `imaging.Resize`, if
   you picked that library instead). Pick a target width, keep the aspect
   ratio, same idea as Python's `image.thumbnail(...)`.
4. **Upload the result** with `s3.Client.PutObject`, to `<source-bucket>
   + "-resized"`, key `"resized-" + originalKey` — same naming as the
   other two versions, so it lands in the same bucket you already have.

## 5. Build it

Matches every other Go Lambda in this repo — nothing new here:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go
```

## 6. Stop here

Don't zip or upload anything by hand. `05-terraform` will zip this binary,
import the two existing buckets, and deploy the function — that's the next
step.
