# renovate-repro-dry-run-artifact-notice

Minimal reproduction: in dry-run mode, Renovate still tries to post the "Artifact update notice" comment, on the placeholder PR `#0`.

PR: https://github.com/renovatebot/renovate/pull/48856

## Current behavior

`go.mod` requires three modules from the `aws-sdk-go-v2` monorepo and pins their `// indirect` dependencies at older versions.

Renovate then skips indirect deps by default, so the `aws-sdk-go-v2 monorepo` group update only changes the three direct requirements.

When `go get` runs during the artifact update, it also bumps 12 indirect dependencies (`credentials`, `sts`, `smithy-go`, ...). Renovate treats those as extra deps and adds an artifact notice `12 additional dependencies were updated`.

With `dryRun: "full"`, `ensurePr()` returns a placeholder PR `#0`. Then `processBranch()` calls `ensureComment()` for the notice without checking `dryRun`:
- GitHub: `GET /repos/<owner>/<repo>/issues/0/comments` returns 404 and fails on `ExternalHostError`.
- GitLab: `GET /projects/<id>/merge_requests/0/notes` returns 404, Renovate logs `ERROR: Error ensuring PR`, and the runner exits non-zero (fails).

If the PR already exists, the dry run actually posts or edits the notice comment.

## Expected behavior

Renovate logs `DRY-RUN: Would ensure artifact notice comment in PR #<number>` and makes no comment API calls, the same as it does for the artifact error comment.

## Steps to reproduce

The bug only shows up when the Renovate branch **already exists, has no open PR, and needs updating**.
If Renovate's update branch doesn't exist yet, a dry run stops at `result: no-work` before it reaches PR handling: in dry-run mode Renovate doesn't push the update commit (`commitSha` is `null`), and with no existing branch either, `processBranch()` returns early.

The feature branch now exists and can be tested.

1. Run Renovate in dry-run mode:

   ```sh
   # via npx
   LOG_LEVEL=debug npx renovate \
     --platform=github \
     --token="$GITHUB_TOKEN" \
     --dry-run=full \
     MGSousa/renovate-repro-dry-run-artifact-notice

   # OR via docker
   docker run --rm -e "LOG_LEVEL=debug" -it renovate:test \
     --platform github \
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
   ```
   WARN: Host error
       "hostType": "github",
       "packageName": undefined,
       "err": {
         "name": "HTTPError",
         "code": "ERR_NON_2XX_3XX_RESPONSE",
         "message": "Request failed with status code 404 (Not Found): GET https://api.github.com/repos/MGSousa/renovate-repro-dry-run-artifact-notice/issues/0/comments?per_page=100",
         "response": {
           "statusCode": 404,
           "statusMessage": "Not Found",
           "body": {
             "message": "Not Found",
             "documentation_url": "https://docs.github.com/rest/issues/comments#list-issue-comments",
             "status": "404"
           },

           ...
         }
       }
   ...
   INFO: External host error causing abort - skipping
   ```
