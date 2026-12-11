# renovate-repro-dry-run-artifact-notice

Minimal reproduction: in dry-run mode, Renovate still tries to post the "Artifact update notice" comment, on the placeholder PR `#0`.
PR: https://github.com/renovatebot/renovate/pull/

## Current behavior

`go.mod` requires three modules from the `aws-sdk-go-v2` monorepo and pins their `// indirect` dependencies at older versions.
Renovate skips indirect deps by default, so the `aws-sdk-go-v2 monorepo` group update only changes the three direct requirements.
When `go get` runs during the artifact update, it also bumps 12 indirect dependencies (`credentials`, `sts`, `smithy-go`, …). Renovate treats those as extra deps and adds an artifact notice `12 additional dependencies were updated`.

With `dryRun: "full"`, `ensurePr()` returns a placeholder PR `#0`. Then `processBranch()` calls `ensureComment()` for the notice without checking `dryRun`:
- GitHub: `GET /repos/<owner>/<repo>/issues/0/comments` returns 404 and fails on `ExternalHostError`.
- GitLab: `GET /projects/<id>/merge_requests/0/notes` returns 404, Renovate logs `ERROR: Error ensuring PR`, and the runner exits non-zero (fails).

If the PR already exists, the dry run actually posts or edits the notice comment.

## Expected behavior

Renovate logs `DRY-RUN: Would ensure artifact notice comment in PR #<number>` and makes no comment API calls, the same as it does for the artifact error comment.

## Steps to reproduce

The bug only shows up when the Renovate branch **already exists, has no open PR, and needs updating**.
If Renovate's update branch doesn't exist yet, a dry run stops at `result: no-work` before it reaches PR handling: in dry-run mode Renovate doesn't push the update commit (`commitSha` is `null`), and with no existing branch either, `processBranch()` returns early.

1. Run Renovate **without** dry-run, so it creates the branch. `prCreation:"approval"` in `renovate.json` holds the PR back:

   ```sh
   LOG_LEVEL=debug npx renovate \
     --platform=github \
     --token="$GITHUB_TOKEN" \
     MGSousa/renovate-repro-dry-run-artifact-notice
   ```

   Branch `renovate/aws-sdk-go-v2-monorepo` now exists with no PR.

2. On `main`, delete the `"prCreation": "approval"` line from `renovate.json` and push. The branch is now behind `main`, so with `rebaseWhen: "behind-base-branch"` Renovate will update it, and with the default `prCreation: "immediate"` it will try to open the PR.

3. Run Renovate in dry-run mode:

   ```sh
   LOG_LEVEL=debug npx renovate \
     --platform=github \
     --token="$GITHUB_TOKEN" \
     --dry-run=full \
     MGSousa/renovate-repro-dry-run-artifact-notice
   ```

   Look in the log for:
   ```
   INFO: DRY-RUN: Would create PR: Update aws-sdk-go-v2 monorepo
   DEBUG: Created Pull Request #0
   DEBUG: Getting comments for #0
   ```
   followed by the 404 on `issues/0/comments`.

   With the fix, the log shows `DRY-RUN: Would ensure artifact notice comment in PR #0` instead.
