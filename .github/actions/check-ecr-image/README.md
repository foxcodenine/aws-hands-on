# Which recommendations images are in ECR?

I use [this action](action.yml) to read the tags in my Amazon ECR repository. [The Go program](main.go) answers three questions in one pass through the list.

| Output | What I learn | Example |
|---|---|---|
| `exists` | Does the exact tag I supplied exist? | `true` for a matching tag, `false` for a missing or omitted tag |
| `current-version` | What is the highest numbered release I can deploy? | `v10`, or empty before the first release |
| `next-version` | What number comes next if I publish a new release? | `v11`, or `v1` for the first release |

## How I use the outputs

In the [tutorial workflow](../../workflows/06-online_store_product_catalog_api.yaml), I check out the code, set up Go and configure AWS credentials before running the action.

### Publishing an image

I pass `git-${{ github.sha }}` as `IMAGE_TAG` because I want to know whether I already built this commit.

```yaml
- name: Check whether this commit has an image
  id: check-image
  uses: ./.github/actions/check-ecr-image
  with:
    repository: ${{ env.REPOSITORY }}
    image-tag: ${{ env.IMAGE_TAG }}
```

The existing Docker login, build and push steps run when `steps.check-image.outputs.exists == 'false'`. For a new numbered release I can read `${{ steps.check-image.outputs.next-version }}`. Looking up a number leaves ECR unchanged.

### Choosing a release to deploy

When I only need the release number, I can leave out `image-tag`.

```yaml
- name: Find the current release
  id: check-image
  uses: ./.github/actions/check-ecr-image
  with:
    repository: ${{ env.REPOSITORY }}
```

I can pass `${{ steps.check-image.outputs.current-version }}` to Terraform for Fargate. If it is empty, I need to publish the first release. I ignore `exists` here because I didn’t ask about a specific tag.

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

Here is a sample response with shortened digests and commit SHAs. The first two tags point to the same image.

```json
{
  "imageIds": [
    {"imageDigest": "sha256:123...", "imageTag": "git-abc123"},
    {"imageDigest": "sha256:123...", "imageTag": "v9"},
    {"imageDigest": "sha256:456...", "imageTag": "v10"}
  ]
}
```

## 3. Check whether the command succeeded

```go
if err != nil {
    return nil, fmt.Errorf("list images in %s: %w", repository, err)
}
```

If AWS denies access, I have no way to tell which tags exist. The program exits with an error before writing any outputs. This prevents a failed lookup from looking like an empty repository.

## 4. Read the tags into Go

```go
type imageID struct {
    Tag string `json:"imageTag"`
}

var response struct {
    ImageIDs []imageID `json:"imageIds"`
}

err = json.Unmarshal(output, &response)
```

I give each entry a named type, `imageID`, so I can pass a list of entries to `inspectImageTags`. The outer struct is anonymous because I only use it to decode the response. Go matches the JSON names in backticks and skips the digest. For example, `response.ImageIDs[0].Tag` contains `git-abc123`.

## 5. Check the commit and compare release numbers

When I look for `git-abc123`, the first entry matches. I keep reading because the highest release might come later. I remove the `v` and compare the numbers so `v10` comes after `v9`. I ignore tags such as `git-abc123`, `local-20270101` and `v01` when counting releases.

The version numbers describe the whole repository. In this example the commit I looked up belongs to `v9`, while the highest release is `v10`.

## 6. Pass the results to GitHub Actions

For that example, Go prints three lines.

```text
exists=true
current-version=v10
next-version=v11
```

In `action.yml`, I pass the repository to Go every time. If I supply a commit tag, I pass it as the second argument. Bash runs only one of these commands.

```bash
if [[ "$IMAGE_TAG" == "" ]]; then
  results=$(go run "$GITHUB_ACTION_PATH/main.go" "$ECR_REPOSITORY")
else
  results=$(go run "$GITHUB_ACTION_PATH/main.go" "$ECR_REPOSITORY" "$IMAGE_TAG")
fi
```

The `$(...)` runs the command and saves what Go prints in `results`. I use `set -e` at the start of the step so a failed lookup stops the script before it writes any outputs.

```bash
echo "$results"
echo "$results" >> "$GITHUB_OUTPUT"
```

The first line shows me the results in the workflow log. The second uses `>>` to append them to GitHub’s output file for this step. The quotes around `$results` keep each output on its own line.

Inside the action, the step ID is `lookup`. The action maps `steps.lookup.outputs.current-version` to its own `current-version` output. In my workflow I named the action step `check-image`, so the next step reads `steps.check-image.outputs.current-version`.
