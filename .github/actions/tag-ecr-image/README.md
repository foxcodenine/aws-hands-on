# How I give an ECR image a release number

I run this action at the end of [registry-push](../../workflows/06-online_store_product_catalog_api.yaml). The [lookup action](../check-ecr-image/README.md) finds the next available number. Once the commit tag is in ECR, this action checks whether that particular image already has a number.

```yaml
- name: Assign or reuse the numbered release
  uses: ./.github/actions/tag-ecr-image
  with:
    repository: ${{ env.REPOSITORY }}
    image-tag: ${{ env.IMAGE_TAG }}
    next-version: ${{ steps.check-image.outputs.next-version }}
```

[action.yml](action.yml) passes the three inputs to [tag-image.sh](tag-image.sh). I use `$GITHUB_ACTION_PATH` to find the script beside the action file, wherever the workflow runs it from.

## What happens when I publish

Suppose I pushed `git-abc123` and the next available number is `v4`. The script asks ECR for the image digest and all the tags pointing to it. The digest identifies the image, so I can tell which tags belong together.

| Tags on that digest | What happens |
|---|---|
| `git-abc123` only | I add `v4` to the same image. Both tags point to one digest. |
| `git-abc123` and `v2` | I keep `v2`, even if another image already has `v3`. |

To add a tag, I read the image manifest by digest with `aws ecr batch-get-image`. The manifest describes the image already stored in ECR. I send it back with `aws ecr put-image` and the new tag. This saves me another Docker build and upload.

## Why I run this action even when the commit tag exists

If a run stops after the Docker push, the commit tag exists but the release number may still be missing. On a retry, the workflow skips the build and push. This action finishes the release or reuses the number it finds.

My repository uses immutable tags. If another publisher takes the number first, I rerun `registry-push` to look up the next available number.
