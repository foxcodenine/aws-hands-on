# Tutorial 02b — next steps

What is left to do. Everything already built is in the [README](../README.md).

## 1. Reconcile with the original CI plan

[`docs/steps/03-github-actions-ci.md`](steps/03-github-actions-ci.md) sketched
out a different shape than what actually got built: a `push`-triggered test
job with a `paths:` filter, a separate `terraform-plan` job (read-only role,
runs on every push), a `terraform-apply` job (write role, manual only), and
a smoke-test job that uploads a real image and polls for the resized output.

What exists now is simpler — one `workflow_dispatch`-only workflow with a
`test` job, a combined `apply` job (fmt → init → validate → apply all in
one), and a `destroy` job, no `push` trigger yet, and no smoke test. That's
a fine place to stop for now, but worth knowing the two documents disagree
before trusting step 3's doc as a description of the current pipeline.

Still open from that original plan, if I want them later:

- A `push` trigger with a `paths:` filter, so `test` runs automatically on
  every push instead of only via manual dispatch.
- A smoke test after `apply`: upload an image to the source bucket, poll
  the resized bucket until the output shows up (or time out), then clean up
  both objects. This is the automated version of the manual check from step
  2, and the kind of thing that would have caught the Lambda timeout bug
  from that step without needing to find it by hand.
