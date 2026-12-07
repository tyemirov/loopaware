# npm Publication Credentials

## Canonical Input

The `react-native-client` resource declares `@loopaware/react-native` at `https://registry.npmjs.org/`.
Set `NPM_API_KEY` in the ignored `.mprlab/deploy/.env` file selected by `environment.source`.
Gateway captures this assignment during manifest admission and supplies it to npm through standard input.
Keep the token outside tracked files and command arguments.

## Loading And Authentication

Gateway validates the selected credential locally before it calls npm.
The registry confirms write access when it accepts publication of an absent version. Gateway checks the exact version and tag. If the version was absent at the initial read, Gateway also compares the registry archive with the sealed archive.
If npm reports an authentication or permission error, check the selected token's publication access to `@loopaware/react-native` and its expiration.
See [npm access tokens](https://docs.npmjs.com/about-access-tokens/) and
[token creation](https://docs.npmjs.com/creating-and-viewing-access-tokens/).

After correcting a failure, repeat the selected command from the [deployment runbook](deployment.md). Gateway reconciles the provider results.

## npm Version Verification

npm can accept an archive with HTTP 202 before its version becomes available to `npm view`.
During this interval, the version read can return `E404`.

LoopAware declares a separate policy for `app_publish.npm.version_verify` in `.mprlab/deploy/resources.yml`.
Its finite `attempt_limit: 1443` covers the four-hour publication time limit with the declared intervals.
Gateway rejects `attempt_limit: 0` at the lifecycle manifest boundary.

Gateway continues until the version becomes available or the remaining four-hour publication time limit ends.
A shorter parent time limit stops the read operation earlier.
The intervals remain 2, 5, and then 10 seconds between attempts.
Terminal errors, including `E401` and `E403`, stop the operation immediately.

With immediate responses, attempt 1442 occurs at 14,397 seconds and attempt 1443 would occur at 14,407 seconds.
The four-hour time limit stops observation before attempt 1443.
Slower responses can cause the time limit to stop observation earlier.

## npm Archive Visibility

The `app_publish.npm.archive_read` operation checks the exact package archive after the version and tag checks.
It uses the version-check intervals and `attempt_limit: 1443` within the unchanged four-hour publication time limit.
A shorter parent time limit still stops the operation earlier.
Terminal authentication and permission errors stop immediately.
Gateway retries `ETARGET` for this archive read. The initial version read and upload have their own attempt limits.

## Deployment policy checks

Run `make deployment-npm-visibility-check` with `uv` and the installed Gateway release selected by [Mobile CI](../.mprlab/MOBILE-CI.md).
The suite runs the installed release plan on a synthetic checkout with a local Git origin. It verifies manifest admission and the selected environment file.
The npm cases use the installed retry policy with simulated time and registry responses. They cover delayed reads, deadlines, terminal errors, and operation-specific limits.
