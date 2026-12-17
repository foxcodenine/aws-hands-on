# Does ECR already have an image for this commit?

In the job’s `env` section, I set `REPOSITORY` to `aws-hands-on-06-recommendations` and `IMAGE_TAG` to `git-${{ github.sha }}`. If I rerun the workflow for the same commit, I can reuse the image already in Amazon Elastic Container Registry (ECR).

## Files in this action

| File | What it does |
|---|---|
| [action.yml](action.yml) | Defines the inputs and output, then runs the Go program. |
| [main.go](main.go) | Calls `imageTagExists` to check ECR for the tag and prints the result. |
| `README.md` | Shows how I use the action and walks through the Go lookup. |

## How I use this action

In the [tutorial workflow](../../workflows/06-online_store_product_catalog_api.yaml), I add this step after checking out the code, setting up Go and configuring AWS credentials.

```yaml
- name: Check whether this commit has an image
  id: check-image
  uses: ./.github/actions/check-ecr-image
  with:
    repository: ${{ env.REPOSITORY }}
    image-tag: ${{ env.IMAGE_TAG }}
```

I use the step ID `check-image` to read its `exists` output. I add this condition to the Docker login, build and push steps so they run only when the tag is missing.

```yaml
if: steps.check-image.outputs.exists == 'false'
```

## 1. Prepare the AWS CLI command

I use Go’s `os/exec` package to run the AWS CLI. In my Lambda functions I usually call AWS through the Go SDK.

```go
command := exec.Command("aws", "ecr", "list-images",
    "--repository-name", repository,
    "--filter", "tagStatus=TAGGED",
    "--output", "json",
    "--no-cli-pager",
)
```

`exec.Command` prepares the same command I could type in a terminal.

```bash
aws ecr list-images \
  --repository-name aws-hands-on-06-recommendations \
  --filter tagStatus=TAGGED \
  --output json \
  --no-cli-pager
```

| Argument | What it does |
|---|---|
| `--repository-name` | Selects the repository to search. |
| `--filter tagStatus=TAGGED` | Includes only images with tags. |
| `--output json` | Returns the results as JSON so Go can read them. |
| `--no-cli-pager` | Prints the results directly without opening an interactive viewer. |

## 2. Run the command

```go
command.Stderr = os.Stderr
output, err := command.Output()
```

The first line sends AWS error messages to the workflow log. The second runs the command and saves its standard output in `output` as a slice of bytes (`[]byte`).

Here’s an example of the JSON in `output`. I’ve shortened the tags and digests for readability.

```json
{
  "imageIds": [
    {"imageDigest": "sha256:123...", "imageTag": "git-abc123"},
    {"imageDigest": "sha256:456...", "imageTag": "git-def456"}
  ]
}
```

## 3. Check whether the command succeeded

```go
if err != nil {
    return false, fmt.Errorf("list images in %s: %w", repository, err)
}
```

If AWS denies access, I have no way to tell whether the tag exists. The function returns an error, and `main` exits with code 1. That fails the lookup step.

## 4. Read the tags into a Go struct

```go
var images struct {
    ImageIDs []struct {
        Tag string `json:"imageTag"`
    } `json:"imageIds"`
}
err = json.Unmarshal(output, &images)
```

I use an anonymous struct here, which means I describe its fields directly where I declare `images`. I could also give the two structs names.

```go
type Image struct {
    Tag string `json:"imageTag"`
}

type ImageList struct {
    ImageIDs []Image `json:"imageIds"`
}

var images ImageList
```

`json.Unmarshal` fills in `images` using the JSON field names in backticks. Go skips `imageDigest` because my struct only asks for the tag. If Go cannot decode the JSON, the lookup fails.

With the example above, I can read the two tags like this.

```go
images.ImageIDs[0].Tag // "git-abc123"
images.ImageIDs[1].Tag // "git-def456"
```

## 5. Look for an exact match

```go
for _, image := range images.ImageIDs {
    if image.Tag == tag {
        return true, nil
    }
}

return false, nil
```

The loop stops as soon as it finds the tag. It reaches `return false, nil` only after checking every entry.

| Tag I look for | Go returns | Workflow decision |
|---|---|---|
| `git-abc123` or `git-def456` | `true, nil` | Reuse the image. |
| `git-xyz789` | `false, nil` | Build and push an image. |
| Any tag when AWS denies access | `false, error` | Stop the job. |

## How the answer reaches the workflow

When the lookup succeeds, `main` prints `true` or `false`. In `action.yml`, Bash saves that answer in the variable `image_exists`.

```bash
echo "exists=$image_exists" >> "$GITHUB_OUTPUT"
```

If Go prints `false`, this line writes `exists=false`. The name on the left creates the `lookup` step’s output. The action passes `steps.lookup.outputs.exists` back to the workflow, where I read it as `steps.check-image.outputs.exists`.
