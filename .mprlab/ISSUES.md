# ISSUES

Entries record newly discovered requests or changes.

Read @AGENTS.md (Workflow section), @POLICY.md, and relevant stack guides before implementing changes.

Format: `- [ ] [B042] (P1) {I007} Title`

- `[ ]` open, `[!]` blocked, `[x]` closed.
- Blocked issues (`[!]`) must include a `Blocked:` line in the body.

Mobile request execution order selected on October 27, 2026:

| Order | Issue | Priority | Reason |
| --- | --- | --- | --- |
| 1 | B149 | P1 | Correct the unique-visit order before new work. |
| 2 | I050 | P1 | Remove the unwanted traffic section before broader interface changes. |
| 3 | F018 | P1 | Establish account settings and shared theme behavior before new controls. |
| 4 | F019 | P1 | Reuse existing seven-day queries, extend shared interval support, then add the mobile selector. |
| 5 | F020 | P1 | Add the site filter with the completed theme and header layout. |

Dependencies:
None of these five issues requires another issue in this set.
The order follows the repository categories: BugFixes, Improvements, then Features.
F018 precedes F019 and F020 to reduce theme rework. This is a sequence preference, not a dependency.

Trend and Engagement already accept `days=7`. Detailed Trend also uses seven days by default.
F019 extended the shared interval parser to accept `interval=7days`.
The mobile selector uses `7days` across its traffic panels through the existing queries.
The issues received their applicable validation in sequence.

This sequence covers the reported mobile requests. Other backlog work retains its existing priority.
B149, B150, B151, and I050 are resolved.
Gateway v7.0.9 passed all 20 B147 policy cases. Complete local and automatic CI passed.

F018, F019, and F020 are resolved from repository validation.
Pull request delivery remains separate.

## BugFixes

- [x] [B191] (P2) Remove manual refresh and save controls from dashboard surfaces.
  The Feedback tab no longer has a Refresh feedback control. New feedback arrives through the feedback event stream. Feedback created while the stream was disconnected used to require that control, so the dashboard now reloads the selected site's feedback when the stream reconnects. The widget test page no longer has a Save widget settings control or a redirect to the dashboard. It saves bubble side, bottom offset, and accent color automatically after each change and shows Saving…, Saved., or Save failed. Its controls stay disabled until the current site settings load, so an early change cannot overwrite them with default values.
  New browser regressions cover live feedback without a refresh control, feedback created during a stream outage, automatic widget test saves, and the pending and failed save states. The live-persistence suite passed. The outage regression failed when the reconnection reload was removed.
  Changed files include `web/app/index.html`, `web/app/widget-test/index.html`, `tests/specs/dashboard-feedback.spec.js`, `tests/specs/widget-test-page.spec.js`, `tests/package.json`, `docs/dashboard.md`, and this tracker.

- [x] [B190] (P1) Create a new site only through an explicit Create site action.
  Autosave sent the create request as soon as the new-site form became valid, which also fixed the default traffic profile. Autosave now skips the new-site draft and persists only edits to existing sites. A Create site button appears only in new-site mode, validates the draft with the dashboard messages, and confirms the creation. The traffic profile stays editable until creation. A Create site request made during another save runs when that save finishes.
  The browser regression failed before the change because the dashboard had no Create site action. It now confirms that no site exists two seconds after valid input and that one site exists after Create site. The site action, aggregate profile, layout, report trend, traffic, and shared UI browser suites passed.
  Changed files include `web/app/index.html`, `tests/specs/dashboard-site-actions.spec.js`, `tests/specs/dashboard-aggregate.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/shared-ui-migration.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [B189] (P1) {F028,B170} Restore the web Locations map for IP-estimated visits.
  The web dashboard rendered only a list when the Locations response contained IP estimates without coordinates. The existing Natural Earth map now shades countries by IP-estimated page views from the displayed rows and keeps the region counts beneath the map. Eligible coordinate signals retain their bubbles. The linked DB-IP credit uses a 10-pixel font at the default browser text size.
  The browser regression reproduced the missing map. All ten surface-parity cases passed in Chromium, including IP-only and mixed responses, country totals, and the attribution size. Generated map checks and browser test type checks passed.
  Changed files include `web/app/index.html`, `tests/scripts/generate-location-world-map.mjs`, `tests/specs/dashboard-surface-parity.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [B188] (P2) {B187} Align LoopAware deployment guidance and checks with Gateway v9.3.27.
  The runbooks still allowed caller overrides for manifest inputs and instructed operators to inspect retained pipeline state. The deployment test also failed on the installed release because it overrode Gateway's Ansible runner.
  The current guidance uses the selected environment file, Gateway's retry and cleanup, and separate phase deadlines. Android signing diagnostics identify the manifest environment file. Mobile CI uses the published v9.3.27 package.
  The installed planner accepted the CalVer manifest on clean `master` with zero changes. All 32 deployment policy cases passed with the installed runner, including conflicting caller values, independent phase budgets, and npm visibility. The mobile adapter, prepared input, and workflow checks passed.
  Changed files include `docs/deployment.md`, `docs/development.md`, `docs/npm-publication.md`, `docs/setup.md`, `.mprlab/AGENTS.APPLE.md`, `.mprlab/AGENTS.DEPLOYMENT.md`, `.mprlab/MOBILE-CI.md`, `.mprlab/POLICY.REPOSITORY.md`, both copies of `android-signing.mjs` and `signing-inputs.mjs`, `scripts/setup-mobile-ci-gateway.mjs`, `tests/deployment/test_npm_visibility.py`, `tests/mobile/android-signing.mjs`, `tests/mobile/gateway-runtime-setup.mjs`, and this tracker.

- [x] [B187] (P1) {B143} Keep the mobile build workspace inside the captured artifact.
  Gateway v9.3.27 rejected mobile preparation because the adapter created its workspace outside the captured source.
  The adapter now creates an owned child directory under the captured `mobile/prepared` source. Gateway captures that source outside Git metadata, so Metro can index the stage.
  The bundle and dependency compatibility checks supply isolated prepared inputs and keep temporary source out of the tracked tree.
  The adapter regression reproduced the mismatch. All 14 staging cases, both production JavaScript bundles, the dependency compatibility check, prepared input verification, and Gateway v9.3.27's source-selection test passed.
  Changed files include both copies of `record-store-preparation.mjs`, `tests/mobile/store-source.mjs`, `tests/mobile/store-bundles.mjs`, `mobile/scripts/glob-compatibility.test.mjs`, and this tracker.

- [x] [B186] (P2) Select CalVer for the LoopAware application release.
  The selected manifest requested SemVer even though the application release policy requires CalVer.
  The manifest now selects CalVer. The configuration audit and all 30 pinned Gateway manifest and npm policy cases passed.
  An isolated Gateway v9.3.27 inspection allocated CalVer with the previous SemVer tag present. The deployment guide records the rollout dependency for retained SemVer receipts.
  Changed files include `.mprlab/deploy/resources.yml`, `docs/deployment.md`, and this tracker.

- [x] [B185] (P2) Keep malformed locale hints from interrupting traffic reports.
  A stored locale consisting of separators caused the visits statistics endpoint to return HTTP 500.
  The collector normalizes valid locale hints, retains explicitly supplied locale regions, and leaves malformed hints empty. Statistics, locations, and CSV reports handle malformed stored values.
  Focused traffic tests reproduced the failure and passed with the race detector. They also cover malformed query and header values, script and numeric region tags, and long valid locale hints.
  Changed files include `go.mod`, `internal/model/visit.go`, `internal/api/visit_collector.go`, `internal/api/site_stats.go`, their tests, and this tracker.

- [x] [B184] {I069} Name the mobile Statistics sort actions for screen readers.
  With VoiceOver hints disabled, the summary cards announce their metrics and totals without identifying the sort action.
  Include the sort action in each card's accessible name and keep the totals and active direction available to screen readers.
  Verify the accessible names and both sort directions for each card on the iOS and Android app flows.
  The accessible-name assertion reproduced the defect. All 120 mobile app-flow checks and the mobile TypeScript check passed after the fix.
  Final `make ci` passed with all 501 browser and API integration cases.
  Changed files include `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, and this tracker.

- [x] [B183] (P2) Keep the web traffic report preview in sync with saved sites.
  The preview could stay blank after a queued rename or show the previous site selection after a save failed.
  The latest successful save refreshes the preview for the selected date range. A failed save keeps the draft site selection and its error visible across date changes and dashboard navigation.
  Chromium reproduced both failures before the fix. The report trend and report-save suites passed all 14 cases, including recovery from a rejected save and consecutive site updates.
  Final `make ci` passed with all 501 browser and API integration cases.
  Changed files include `web/app/index.html`, `tests/specs/dashboard-report-trend.spec.js`, and this tracker.

- [x] [B182] (P1) Restore mobile dependency CI with patched ws, minimatch, and terser.
  The F027 `make ci` run failed at `make mobile-glob-compatibility-check` because the mobile audit reported advisories for installed versions in both lockfiles.
  The findings are GHSA-37g9-w4hg-h9qr for ws, GHSA-cf2h-pxjq-68xw, GHSA-c859-jr93-m5j4, and GHSA-hqmv-qgp3-jx75 for minimatch, and GHSA-6jpm-p5cq-9q44 for terser.
  Both lockfiles now resolve ws 6.2.7, 7.5.14, and 8.23.1, minimatch 11.0.10, and terser 5.51.4. The source and prepared minimatch overrides, config checks, and native preparation record agree.
  The source, prepared, and staged dependency audits passed with zero vulnerabilities. Expo consumer compatibility, mobile checks, and native preparation validation passed.
  Final `make ci` passed with the repository-pinned Gateway v9.1.0.
  `mobile/package-lock.json` SHA-256 changed from `bceb444ae62372e51e6e71c0c3d186d1093bdaacef916d6fccd4304fbb9b2d70` to `149efb64df7c2a415188cb9b40d5a6aa3f5d82bb1787790db7bfbc223e07aacf`.
  `mobile/prepared/package-lock.json` SHA-256 changed from `00d0d4486d9669470899c9d0967d412fa736bc7682d2485f9ed0b89bfe5113f7` to `e59bd731c6a0aac0dfdea6419d01fe5e4dcd1695d2bd68349c299a095d410ef6`.
  Changed files include both mobile package manifests and locks, both mobile config validators, `mobile/scripts/glob-compatibility.test.mjs`, `mobile/prepared/native-preparation.json`, and this tracker.

- [x] [B181] (P1) Restore mobile dependency CI with patched glob and cross-spawn.
  The F026 `make ci` run at `5cfe7a56ca1c` reached `make mobile-glob-compatibility-check` and the package audit failed.
  Both tracked lockfiles resolve glob 14.0.2 (GHSA-qxr8-q827-836c) and cross-spawn 7.0.6 (GHSA-ghv9-86vm-4v8m).
  Both updated lockfiles resolve glob 14.0.6, cross-spawn 7.1.2, minimatch 11.0.5, and its matcher dependency 1.1.0. The source and prepared overrides and native preparation record agree.
  The mobile dependency audit reported zero vulnerabilities in all three installations. Expo consumer compatibility, mobile checks, and preparation validation passed.
  Final `make ci` passed with the repository-pinned Gateway v9.1.0.
  `mobile/package-lock.json` SHA-256 changed from `d87c2c6aa4991cb59d75177d8254fe8cd9cb9f49cd424a2df0a221f9d05ec2cc` to `bceb444ae62372e51e6e71c0c3d186d1093bdaacef916d6fccd4304fbb9b2d70`.
  `mobile/prepared/package-lock.json` SHA-256 changed from `29958d08c017a63f4455b279dd05755d23c8ddebaf9d4cc0dcd16eded8a959d5` to `00d0d4486d9669470899c9d0967d412fa736bc7682d2485f9ed0b89bfe5113f7`.
  Changed files include both mobile package manifests and locks, both mobile config validators, `mobile/scripts/glob-compatibility.test.mjs`, `mobile/prepared/native-preparation.json`, and this tracker.

- [ ] [B180] Keep mobile app header controls clear at the largest text size.
  On the 375-point iPhone SE simulator running iOS 27.0, select the largest accessibility text size and open the dashboard or Statistics.
  The LoopAware wordmark overlaps the Statistics or Dashboard icon, and the account avatar initial clips inside its button.
  Keep the wordmark and both header controls legible at the largest text size.

- [x] [B179] (P1) Make dashboard label tests independent of shard order.
  Evidence: PR #442 run `44814058618`, Integration 2/3 job `136557693785`, times out waiting for a selected site in its first label test. The failing spec created no site and depended on data from earlier specs in the unsharded suite. Matrix fail-fast cancels the other jobs, then the aggregate test gate fails.
  Requirements: Create the label spec's required site through the public API and verify it against a fresh integration database.
  Resolution: The label spec creates one site with a unique origin through the real API in `beforeAll`. Added a focused label-only integration command.
  Validation: The label-only run against a fresh database reproduced the same 90-second selected-site timeout before the fix. `LOOPAWARE_TEST_SUITE=test:dashboard-labels make test-integration` now passes all 73 cases, including new-site mode and the selected-site Admin controls. Focused diff review and `git diff --check` pass. Final `make ci` passed with all 491 browser and API integration scenarios.
  Files: `tests/specs/dashboard-labels.spec.js`, `tests/package.json`.

- [x] [B178] (P1) Trust the actual owned proxy network for detailed visitor addresses.
  Evidence: Caddy is 192.168.96.5 on mprlab-runtime 192.168.96.0/20, while the live LoopAware service receives TRUSTED_PROXY_CIDR=172.19.0.0/16. Forwarding headers are stripped and all 192 inspected rows store private proxy addresses.
  Resolution: The application manifest now trusts 192.168.96.0/20. Existing untrusted forwarding and edge geo rejection remains enforced. The separate ingress rate-limit exemption list is unchanged.
  Validation: The manifest regression reproduced the mismatch. HTTP regressions cover public IPv4/IPv6 through the private proxy, chained forwarding, untrusted spoofing, missing/malformed headers, and IPv4-mapped addresses. The isolated Docker proxy security suite passes all seven cases. Independent architect review approved the trust boundary. Final `make ci` passed, including all 484 browser and API integration scenarios.
  Files: `.mprlab/deploy/resources.yml`, `cmd/configaudit/traffic_identity_test.go`, `internal/api/traffic_identity_transport_test.go`, `Makefile`, and `docs/deployment.md`.

- [x] [B177] (P1) Exclude identifiable browser audit tools from visitor metrics.
  Expected behavior excludes recognized automated traffic from the human traffic report.
  The tyemirov.net thirty-day export inspected on November 19 contains seven Los Angeles bucket page views from five distinct identifiers whose user agents identify HeadlessChrome, Google-InspectionTool, or Chrome-Lighthouse.
  All seven appear in the non-bot report. The collector's token list omits these tool identifiers.
  Resolution: A shared classifier marks the three audit signatures. A transactional startup migration updates only their historical bot flags in 500-row keyset batches, writes a one-time completion marker, and logs the committed affected-row count. Human rows, private proxy rows, and all other fields are preserved.
  Validation: The first final CI run exposed the human browser fixture using HeadlessChrome; both pixel requests returned 200 and were correctly marked automated. The fixture now selects Playwright Desktop Chrome, with all eight browser pixel/reload cases passing. Production filtering is unchanged. Collection and historical stats/location HTTP regressions pass. Storage fixtures prove 1,103 corrected rows, rerun zero, shared human/tool identifiers, preserved evidence, update rollback, and completion-marker rollback. Independent architect review approved the change. Final `make ci` passed, including all 484 browser and API integration scenarios.
  Files: `internal/model/traffic_user_agent.go`, `internal/storage/traffic_audit_migration.go`, `internal/storage/traffic_audit_migration_test.go`, `internal/storage/database.go`, `internal/api/visit_collector.go`, `internal/api/traffic_identity_transport_test.go`, `cmd/server/main.go`, `cmd/server/traffic_identity_test.go`, `Makefile`, `tests/package.json`, `tests/specs/traffic-integration.spec.js`, and `docs/integrations.md` / `docs/deployment.md` / `docs/development.md`.


- [x] [B176] (P1) Restore anonymous pulls of the Pingwin integration image
  Evidence: PR #440 run `44591868868`, Integration 1/3 job `135799709915`, failed before tests when GHCR rejected the private Pingwin image pull as unauthorized. Matrix fail-fast cancelled the other jobs; the aggregate test gate then failed.
  Resolution: Changed Pingwin package visibility to public with the user's explicit approval. Documented public integration-image visibility as the anonymous-pull prerequisite. The CI workflow retains anonymous pulls.
  Validation: `make github-workflow-check` passed all 20 cases. GitHub's package API confirms public visibility. `docker --config <empty-config> manifest inspect ghcr.io/tyemirov/pingwin:latest` returned the image index anonymously, advertising amd64 and arm64 images. Independent architect review approved the correction. The PR workflow supplies the final delivery gate.
  Files: `docs/development.md`.

- [x] [B174] (P1) Use a standard home icon for mobile dashboard navigation
  Resolution: Replaced the font-dependent glyph with the official MIT-licensed Bootstrap Icons v1.13.1 house SVG, bundled locally with themed tint and the existing accessible Dashboard button.
  Validation: Regression failed before the fix; iOS and Android app-flow checks and Chromium light/dark SVG rendering passed. Final `make ci` passed, including all 484 browser/API integration scenarios.
  Files: `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `mobile/assets/bootstrap-house.svg`, `mobile/assets/bootstrap-icons-LICENSE.txt`.

- [x] [B175] (P1) Preserve detailed visitor counts in mixed traffic reports
  Resolution: Mixed reports preserve detailed per-site unique counts, use one UTC window, and query each traffic profile from its own storage. Combined totals and daily-count visitor metrics remain null. Mobile Statistics explains the limitation and labels daily-count rows as requests.
  Validation: Public HTTP regression reproduced the null detailed count. Tests cover repeated visitors across days, empty identifiers, bots, empty sites, and one-day boundary consistency. Independent architect review approved the change; `make test-unit`, `make mobile-check`, and final `make ci` passed, including all 484 browser/API integration scenarios.
  Files: `internal/api/aggregate_portfolio.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/aggregate_reports_test.go`, `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `docs/api.md`, `docs/dashboard.md`.

- [x] [B173] (P1) Select the installed Gateway runtime in deployment policy tests
  Evidence: The fixture treated a command name as a local path and derived runtime assets from launcher ancestry. The installed launcher selects a sealed runtime with a separate executable and assets.
  Change: Resolve the configured command through PATH. Capture structured arguments and the selected Ansible config and physical executable at the real controller child boundary. Keep that runtime identity throughout the policy fixtures without contacting providers.
  Validation: All publication-window, authentication, retry, manifest, and environment-isolation assertions pass. Both the default command and an explicit installed executable pass, including a fixture path with spaces. Final local CI passed at `4ae7e0f`; source delivery is PR #439.
  Focused result: `make deployment-npm-visibility-check` passed all 30 cases with the default command and again with the explicit installed launcher.

- [x] [B172] (P1) Restore the current mobile dependency audit
  Evidence: The deepmerge advisory was withdrawn on November 16, 2026. Its obsolete review deadline stopped the controlled audit. Current npm audit separately reports GHSA-474x-hrwr-fgx4 in fast-xml-parser 5.11.1.
  Change: Resolve patched fast-xml-parser 5.12.1 through the existing dependency ranges. Retire the withdrawn advisory exception and its expiration contract. Preserve the local deepmerge patch, provenance, exact installations, and runtime behavior checks. Reject every registry vulnerability and invalid report.
  Validation: Controlled audit cases cover zero findings, reported findings, malformed counts, registry failures, incorrect provenance, unexpected installations, and altered local code. Canonical preparation and the synchronized audit inputs pass. Final local CI passed at `4ae7e0f`; source delivery is PR #439.
  Focused result: Canonical preparation, source and prepared audits and behavior checks, audit controls, preparation checks, native configuration checks, and mobile type and app-flow checks passed. The prepared product snapshots retain their prior content; audit and dependency inputs are synchronized.
  `GOTOOLCHAIN=go1.27.4 make security-audit` passed, including the zero-vulnerability dependency gate.

- [x] [B171] (P1) Restore delivery through the current managed Pingwin client
  Evidence: The deployed traffic-report test failed. The source notifier called the removed `pinguin.NotificationService`; the current service returned `Unimplemented`.
  Change: Use official client v1.1.12, managed tenant API key authorization, current private-LAN capability, and strict current config. Remove copied protocol bindings and caller-selected tenants. Client construction is lazy; operation deadlines bound sends.
  Local Compose uses the current Pingwin image and mounted config. Focused validation also proves a blocking RPC returns `DeadlineExceeded` within the configured operation budget.
  Validation: Current-wire adapter tests and configuration checks cover bearer authorization, payloads, failure statuses, and unavailable delivery. The actual application notifier sent `notif-1795039975621360578` to the owner's Gmail; SPF, DKIM, and DMARC passed. Final local CI passed at `4ae7e0f` with Go 1.27.4 and Android Studio JDK 21, including all 484 browser scenarios. Source delivery is PR #439; production activation is separate. Hosted CI remains blocked by private registry access.

- [x] [B170] (P1) Remove country-only points from the location map
  Goal:
  Show map points only when the signal has more detail than a country or browser language.

  Evidence:
  The browser locale `en-US` produces a United States point at the country center.
  The map presents this point as a visitor location.

  Requirements:
  - Remove browser locale and country-only points from both maps.
  - Keep their counts below the map with clear signal labels.
  - Keep timezone points and edge coordinates.
  - Keep unknown and local network counts outside the map.

  Validation:
  Verify mixed and country-only data through browser tests and the mobile app-flow harness.
  Run `make test-surface-parity`, `make mobile-app-flow-check`, and final `make ci`.

  Resolution:
  Browser language and country-only signals have no map points.
  Rows below the map keep their counts and identify the signal.
  City metadata without coordinates has a separate label. Timezone points show an estimate note.
  The browser and mobile tests cover edge confidence values of 84, 88, and 95.

  Review:
  Independent review found no remaining defects.
  Role: `mpr-architect`. Actual model: `gpt-6-astra`. Requested effort: `high`.
  The fixed role supplies the effort. Separate runtime effort confirmation is unavailable.

  Validation results:
  The new browser and mobile regressions failed before the source correction.
  Final `make ci` passed with installed Gateway `v9.1.0` selected through its absolute executable path.
  All 484 browser/API cases, 98 mobile app-flow cases, and 30 publication-policy cases passed.
  Mobile validation used the app-flow harness for iOS and Android. Both production JavaScript bundles compiled.

  The changed prose passed the scoped language check and language review. `git diff --check` passed.

  Changed files:
  `web/app/index.html`, `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`,
  `tests/specs/dashboard-surface-parity.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `README.md`, and this tracker.

- [x] [B169] (P1) Correct the Statistics header layout
  Goal:
  Put Statistics to the left of the account avatar on web and mobile.

  Evidence:
  The user confirmed the required position on November 10, 2026.
  Both interfaces put Statistics on the right. Reports also shows dashboard back buttons.
  This correction supersedes the interface requirements in F024 and B162.

  Requirements:
  - Put Statistics to the left of the avatar.
  - Show the Statistics icon on the dashboard. Show the Dashboard icon in reports.
  - Use the header icon to open reports or the selected dashboard.
  - Remove the dashboard back buttons. Use a close icon for mobile settings.
  - Keep the selected site, tab, traffic interval, and automatic report writes.

  Validation:
  Verify browser layout at narrow and wide widths. Verify mobile app flows for iOS and Android.
  Run `make test-surface-parity`, `make mobile-app-flow-check`, and final `make ci`.

  Resolution:
  The header icon is to the left of the avatar on both interfaces.
  The Statistics and Dashboard icons identify the available destination.
  Both views keep the account menu. Mobile settings has a close icon.
  Navigation keeps the selected site, tab, traffic interval, and automatic schedule writes.

  Review:
  Independent review found no remaining defects.
  Role: `mpr-architect`. Actual model: `gpt-6-astra`. Requested effort: `high`.
  The fixed role supplies the effort. Separate runtime effort confirmation is unavailable.

  Validation results:
  Both layout regressions failed before the source correction.
  Eight focused browser cases and 95 mobile app-flow cases passed before B170.
  Final `make ci` passed with installed Gateway `v9.1.0` selected through its absolute executable path.
  All 484 browser/API cases, 98 mobile app-flow cases, and 30 publication-policy cases passed.
  The changed prose passed the scoped language check and language review. `git diff --check` passed.

  Changed files:
  `web/app/index.html`, `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`,
  `tests/specs/dashboard-surface-parity.spec.js`, `tests/specs/dashboard-traffic.spec.js`,
  `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `README.md`, and this tracker.

- [x] [B168] (P1) Match the shared Caddy operation policy
  Goal:
  Use the declared operation policy of the deployed Caddy service for the LoopAware API route.

  Evidence:
  `make deploy` fails with `deployment_graph.configuration_policy_conflict` for `loopaware-api-ingress`.
  The current `singleton-caddy` provider uses the policy from iRoom `v1.0.39`.

  Requirements:
  - Set the route operation timeouts and polling to the deployed provider values.
  - Keep the root pipeline completion limit at `5h30m`.
  - Keep the route hostname, access rules, handler, and upstream.

  Validation:
  Gateway `v9.1.2` compiled the manifest. The effective route fingerprint exactly matched the deployed provider fingerprint.
  The root completion limit remains `5h30m`. The route completion limit is `30m`.
  The Governor structural check passed with six existing managed-document differences.
  `git diff --check` and the changed-prose check passed.

  Resolution:
  The API route declares the deployed Caddy operation policy.
  The read-only deployment plan requires synchronized `master` and follows the merge.

  Changed files:
  `.mprlab/deploy/resources.yml` and this tracker.


- [x] [B167] (P1) Give the API route an application identity
  Goal:
  Use a LoopAware route ID that differs from other application route IDs.

  Evidence:
  `make deploy` fails with `deployment_graph.singleton_conflict` for `configuration/caddy/caddy_route/public-api`.
  TAuth uses `public-api` for `tauth-api.mprlab.com` in the deployment state.

  Requirements:
  - Use `loopaware-api-ingress` as the LoopAware route ID.
  - Keep the hostname, TLS, access rules, handler, and upstream.

  Validation:
  Gateway `v9.1.2` accepted the manifest and compiled `loopaware-api-ingress`.
  The Governor structural check passed. Six existing managed-document differences remain.
  `git diff --check` and the changed-prose check passed.

  Resolution:
  The LoopAware API route uses `loopaware-api-ingress`.

  Changed files:
  `.mprlab/deploy/resources.yml` and this tracker.


- [x] [B166] (P1) Use the current Android private-input request contract
  Goal:
  Read captured Android signing inputs through the installed Gateway provider scope.

  Evidence:
  The v9.1.0 release attempt for `v1.1.14` failed during mobile artifact preparation after complete CI passed.
  The adapter omitted the required `scope` field. The SDK rejected the request before credential resolution.
  Provider scope exposes the native signing variable names. Resource scope uses different canonical input names.
  The existing real SDK signing fixture bypassed the application capture helper.

  Requirements:
  - Use explicit provider scope and preserve the consuming repository root.
  - Keep original-root qualification, registered signing identity, and private-input isolation.
  - Exercise the actual helper inside the real SDK release fixture.
  - Preserve the failed release and all retained lifecycle state.

  Validation:
  Reproduce the failure through the installed runtime, then pass focused mobile checks and complete CI.
  The real SDK fixture reproduced failure before correction and now reaches controlled Gradle exit 29 for both path forms.
  All 93 mobile app-flow cases, TypeScript checks, and source-staging checks pass.

  The final Gateway-owned `make ci` passed on source `2ffce9c` with Gateway `v9.1.0`.
  All 483 browser/API cases, 93 mobile app-flow cases, and 30 policy cases passed.

  Resolution:
  The signing capture explicitly selects provider scope and preserves the consuming repository root.
  Real SDK checks verify keystore qualification and private-input isolation.

  Changed files:
  `mobile/scripts/android-signing.mjs`, `mobile/prepared/scripts/android-signing.mjs`,
  `tests/mobile/android-signing-source.mjs`, `tests/mobile/android-signing-context.mjs`, and this tracker.

- [x] [B165] (P1) Use current Gateway lifecycle commands
  Goal:
  Run the installed Gateway v9 lifecycle through the public Make targets.

  Evidence:
  `make deploy` calls removed command `app-deploy` and exits with status 2 under Gateway `v9.1.0`.
  The installed runtime accepts the current manifest. Its public commands are `release`, `publish`, and `deploy`.

  Requirements:
  - Use the current public commands and preserve caller inputs, closed standard input, and failure status.
  - Use Gateway `v9.1.0` in hosted CI and its setup tests.
  - Preserve accepted manifest identities, private input references, and internal operation policies.
  - Document the complete lifecycle that `make deploy` executes.

  Validation:
  Run the public Make regression, runtime setup checks, installed publication-policy checks, and full CI before activation.
  Hosted CI reproduced an obsolete `app-release` call in the signing fixture.
  Local validation also reproduced obsolete Makefile assertions in the mobile configuration validator.
  The correction updates both source checks and the prepared source copy.

  Results:
  Full local `make ci` passes with installed Gateway `v9.1.0`.
  All 483 browser/API cases, 93 mobile app-flow cases, and 29 publication-policy cases pass.
  The wrapper, configuration, signing, and hosted setup checks pass. Independent review found no remaining defects.

  Resolution:
  Public Make targets use Gateway v9 commands. The accepted manifest and internal timeout policies stay unchanged.

  Changed files:
  `Makefile`, `tests/lifecycle-entrypoint.test.mjs`, `scripts/setup-mobile-ci-gateway.mjs`, `tests/mobile/gateway-runtime-setup.mjs`,
  `tests/deployment/test_npm_visibility.py`, `README.md`, and this tracker.
  Also changed: `tests/mobile/android-signing-context.mjs`, `mobile/scripts/validate-mobile-config.mjs`, and `mobile/prepared/scripts/validate-mobile-config.mjs`.
  Runbook: `docs/npm-publication.md`.

- [x] [B164] (P1) Validate mobile map detail metadata
  Goal:
  Reject invalid location metadata at the API boundary before the mobile map renders.

  Evidence:
  The PR 427 integration displays location source and confidence. The API client accepted absent or invalid metadata.
  The public API regression failed because the invalid response did not cause an error.
  The app-flow regression failed because the interface did not show the expected API error.

  Requirements:
  - Validate location metadata strings and confidence from zero through 100 at the API boundary.
  - Show the API error without a map when the response has invalid metadata.

  Validation:
  The API boundary and all 93 app-flow checks pass. TypeScript checks and full local `make ci` pass.
  Full CI passes all 483 browser/API cases and 29 publication-policy cases with the repository-pinned Gateway `v8.0.1`.
  Independent review found no remaining defects.

  Resolution:
  The API boundary rejects invalid location metadata. The app shows the API error before map rendering.

  Changed files:
  `mobile/src/api.ts`, `mobile/scripts/test-api-boundaries.mjs`, `mobile/scripts/test-app-flow.mjs`, and this tracker.

- [x] [B163] (P1) Remove the mobile compiler dependency from browser map tests
  Goal:
  Run the map-image browser test in an independent integration shard.

  Evidence:
  PR 429 run `42711386315` failed in Integration 2/3 with `Cannot find module '@typescript/typescript6'`.
  The test loaded that package from `mobile/node_modules`. The integration shard installs only browser test dependencies.
  The aggregate `test` check failed because the integration shard failed.

  Requirements:
  - Use the existing Node 24 runtime to remove TypeScript annotations from the two map modules.
  - Preserve the browser image, Unicode, and geographic assertions.
  - Verify the browser cases without installed mobile dependencies.

  Validation:
  - Run `make test-surface-parity` with the mobile dependency directory absent.
  - Restore that directory and run final `make ci`.

  Resolution:
  The browser test uses `stripTypeScriptTypes` from `node:module` with the configured Node 24 runtime.
  The test retains the actual renderer, image decode, Unicode labels, and geographic assertions.

  Validation results:
  The unchanged test reproduced the GitHub failure without `mobile/node_modules`.
  With the fix, all eight browser cases passed without mobile dependencies. An exit trap restored that directory.
  Final `make ci` passed, including 483 browser/API cases, 86 mobile app-flow cases, and 29 publication-policy cases.
  Backend checks, race checks, source staging, and both production JavaScript bundles passed.
  The environment selected the repository-pinned Gateway `v8.0.1`.

  Independent review found no code defects.
  Reviewer: `/root/review_parity`. Actual model: `gpt-6-astra`. Requested effort: `high`.
  Separate runtime effort confirmation was unavailable.

  Changed files:
  `tests/specs/dashboard-surface-parity.spec.js` and `.mprlab/ISSUES.md`.


- [x] [B162] (P2) Keep report schedule edits during header navigation

  Goal:
  Keep schedule edits when the operator opens the dashboard from Reports through the header.

  Evidence:
  The Statistics control opens Reports again and stops the automatic write within its 800 ms interval.
  Before the code change, the browser test failed because the edited time changed from `13:25` to stored `07:15`.

  Requirements:
  - Show the dashboard icon and `Back to dashboard` label when Reports is open.
  - Show the Statistics icon and label on the dashboard.
  - Complete automatic schedule writes before the dashboard opens.
  - Keep the selected site and dashboard tab.

  Validation:
  - Use the browser clock to open the dashboard before the automatic write starts.
  - Verify the displayed time and stored schedule.
  - Run `make test-surface-parity` and `make ci`.

  Resolution:
  The header shows a dashboard icon in Reports and the Statistics icon on the dashboard.
  Automatic schedule writes complete before header navigation opens the selected site and tab.
  Newer edits remain after an earlier write completes.
  A failed write keeps Reports open with the edited values for another attempt.

  Validation results:
  `make test-surface-parity` passed all eight browser cases, including pending, active, and failed writes.
  Final local `make ci` passed, including 483 browser/API cases.
  The environment selected installed Gateway `v8.0.1` for platform `darwin-arm64` through `MPRLAB_GATEWAY_EXECUTABLE`.
  The changed prose passed the scoped language check and language review.

  Changed files:
  `web/app/index.html`, `tests/specs/dashboard-surface-parity.spec.js`, `README.md`, and `.mprlab/ISSUES.md`.

- [ ] [B161] (P1) Resolve the installed Gateway command in deployment tests

  Goal:
  Use the documented Gateway executable selection in the publication policy tests.

  Evidence:
  The bare command failed because the fixture treated it as a repository-relative path.
  The public launcher passed version checks, but the fixture derived an incorrect SDK directory from its location.
  The installed versioned runtime has the required SDK directory and the same version identity.

  Requirements:
  - Resolve the selected command at the process boundary.
  - Derive test SDK paths from the selected runtime rather than the public launcher location.
  - Keep each test operation on one captured runtime.

  Validation:
  - Verify the documented command name, public launcher path, and versioned runtime selection.
  - Run `make deployment-npm-visibility-check` and final `make ci`.

  Scope:
  P004 selects the installed `v7.0.9` runtime explicitly for code validation.
  This test-system correction is separate from the mobile interface changes.

- [ ] [B160] (P2) Keep the site-header role visible with large text

  Goal:
  Keep the selected site's role within the mobile viewport at large text sizes.

  Evidence:
  P004 native acceptance exposed the existing role badge outside the viewport.
  This occurred on the 375-point iOS simulator and the Android emulator with text scale `2.0`.
  The selected-site header implementation was unchanged by P004.

  Requirements:
  - Keep the site name and role visible with large text.
  - Adapt the selected-site header layout to the available width.

  Validation:
  - Add public interface coverage before the layout change.
  - Verify native layout at normal and large text sizes.

  Scope:
  This issue is separate from the avatar, site filter, and overview card changes in P004.

- [x] [B159] (P1) {B158} Use authenticated photo delivery on Android

  Goal:
  Load the mobile account photo through the active session on both platforms.

  Evidence:
  Android 17 API requests carried the local session cookie. The native image request omitted the cookie and returned `401`.
  The same iOS 27 image request carried the cookie and showed the photo.

  Requirements:
  - Use one authenticated binary-image path on both platforms.
  - Convert the image bytes through the native FileReader adapter.
  - Cancel obsolete loads and isolate account images.
  - Keep the email initial for absent or failed photos.

  Validation:
  - Reproduce the transport failure through the public app entry point.
  - Verify session recovery, cancellation, account changes, and native image rendering.
  - Run focused mobile checks and final stack `make ci`.

  Implementation:
  The shared API client loads photo bytes with the active session and converts them through native FileReader.
  The client accepts the current generic binary image response and closes each allocated image buffer.
  Obsolete requests stop before another authentication attempt or photo update.
  Foreground return starts a new photo request. Each request has a separate image decoder state.

  Validation results:
  The public app-flow suite passed all 58 cases. API boundary and type checks passed.

  Native photo checks passed on iOS 27 and Android 17, including PNG bytes with `application/octet-stream`.
  Both clients kept the next account photo after the previous account's delayed responses completed.
  Native image failure showed the email initial. Foreground return restored the photo without another account request.
  Independent review found no remaining code defects. Final `make ci` passed. P004 records the selected runtime and complete validation result.

  Changed files:
  `mobile/src/api.ts`, `mobile/src/avatar.ts`, `mobile/App.tsx`, both mobile test scripts, `README.md`, and this tracker.

  Resolution: Authenticated photos and automatic foreground recovery passed code and native validation.

- [x] [B158] (P1) Restore the mobile account photo

  Goal:
  Show the signed-in account photo in the mobile header.

  Evidence:
  The backend supplies relative photo URLs. The native image receives these URLs without an API origin.
  The supplied screenshot shows an empty avatar circle.

  Requirements:
  - Resolve account image URLs at the mobile API boundary.
  - Load authenticated images through the active account session.
  - Show the email initial while the photo loads or cannot be shown.
  - Keep account photos isolated during account changes and delayed responses.

  Validation:
  - Add public app-flow and image-endpoint regressions before production edits.
  - Verify image loading in an iOS simulator and Android emulator.
  - Run focused mobile checks and final stack `make ci`.

  Implementation:
  The account boundary resolves relative image addresses against the configured API address.
  The avatar shows the email initial during image transfer and after image failure.
  Account and image changes replace the previous avatar state. B159 supplies the authenticated image transport.

  Validation results:
  The initial public regression failed because the native image received `/api/me/avatar?v=123` without an origin.
  The corrected account boundary passed relative, absolute, inline, and invalid-address cases.
  The shared mobile suite and native photo checks passed. Final `make ci` passed. P004 records the selected runtime and complete validation result.

  Changed files:
  `mobile/src/api.ts`, `mobile/App.tsx`, both mobile test scripts, `README.md`, and this tracker.

  Resolution: The mobile header shows the account photo or email initial.

- [x] [B157] (P1) Declare exempt iOS encryption for TestFlight builds
  Goal:
  Prevent the current system-only encryption use from blocking internal TestFlight builds.

  Evidence:
  Apple processed build `215472654` from release `v1.1.12` but reported `MISSING_EXPORT_COMPLIANCE`.
  The source config and generated Info.plist omit the encryption declaration.
  The current application uses Apple networking, Keychain, and system crypto APIs.

  Requirements:
  - Declare `ios.config.usesNonExemptEncryption` as Boolean false in the Expo source config.
  - Generate `ITSAppUsesNonExemptEncryption` as Boolean false in the prepared iOS Info.plist.
  - Preserve the declaration through the built metadata cleanup phase.
  - Reject absent, incorrect, or ambiguous source and native declarations before the native SDK call.
  - Verify the current encryption use and document the declaration.

  Validation:
  - Reproduce the absent declaration through the actual Expo native generator before the source change.
  - Verify generated metadata and cleanup preservation through public build entry points.
  - Run complete local CI after the final stack change.

  Status:
  Source config and generated native metadata declare Boolean false for the current Apple system-only encryption use.
  Native preparation records the semantic value and rejects absent, incorrect, string-valued, or duplicate declarations before the SDK call.
  The release cleanup phase preserves Boolean false.

  The actual Expo generator and public build adapter reproduced the omission before the fix.
  All 14 adapter cases, 12 preparation cases, and seven release metadata cases passed.
  Complete local `make ci` passed, including all 475 integration cases and 40 mobile app-flow cases.
  Resolution: The iOS encryption declaration is automatic and verified through native preparation and release metadata checks.

  Provider recovery:
  The separately authorized Apple API update set the existing build declaration to false.
  Build `1.1.0 (215472654)` reached `IN_BETA_TESTING` and appears in the existing LoopAware Testers internal group.

  Changed files:
  `mobile/app.config.js`, `mobile/scripts/record-store-preparation.mjs`, and `mobile/scripts/release-metadata.test.mjs`.
  Also changed: `tests/mobile/ios-scene-generation.mjs`, `tests/mobile/store-source.mjs`, and generated files under `mobile/prepared/`.
  Documentation: `README.md`, `.mprlab/TERMINOLOGY.md`, and this tracker.

- [x] [B156] (P0) Wait for the integration cleanup guardian before setup
  Goal:
  Start the integration topology only after its cleanup guardian can receive cleanup signals.

  Evidence:
  Automatic run `40809112221` failed with guardian status 143 during a fast integration runner fixture.
  The parent starts topology work before the child installs its signal traps.
  A fast parent can send the cleanup signal during this startup interval.
  The hosted log does not prove the exact signal order.

  Requirements:
  - Require a child readiness acknowledgment before topology setup.
  - Reject child exit before readiness and preserve its failure status.
  - Preserve independent cleanup after parent exit and the original test failure status.
  - Remove owned readiness resources and release the integration lock.
  - Preserve guardian and main cleanup failure diagnostics.

  Validation:
  - Reproduce premature setup through the public integration runner with a controlled child failure.
  - Verify fast success, early child exit, parent exit, and cleanup failure cases.
  - Pass focused checks, independent review, complete local CI, and fresh automatic CI.

  Progress:
  The public regression reproduced topology setup after an early guardian exit.
  The runner now requires a readiness acknowledgment after the child installs its signal traps.
  Both cleanup paths report removal errors and continue topology and lock cleanup.
  Focused cases passed for early exit, fast success, parent exit, and cleanup error precedence.
  Both real Docker cleanup controls passed with all owned resources absent.
  Independent source review found no remaining defects.
  Complete local `make ci` passed in 542.308 seconds, including all 475 browser cases and 29 SDK policy cases.
  All six automatic matrix jobs and the aggregate gate passed in run `40813387731`.

  Changed files:
  `tests/scripts/run-integration.sh`, `tests/scripts/test-integration-runner.sh`, and this tracker.

- [x] [B155] (P0) Preserve manifest environment ownership in lifecycle wrappers
  Goal:
  Let the installed Gateway resolve configuration once from caller values and the selected manifest input.

  Evidence:
  Each lifecycle Make wrapper clears declared caller inputs and sources `configs/.env.loopaware` before SDK manifest processing.
  The selected manifest declares `.mprlab/deploy/.env` as its `environment_file`.
  The extra reader can override caller values and the selected file.
  The current public test and npm documentation require this incorrect behavior.
  No live provider failure or credential collision was established.

  Requirements:
  - Pass caller environment values to the installed SDK unchanged.
  - Let Gateway read only the manifest-selected environment file.
  - Preserve the installed runtime selection, application root, closed standard input, and failure status.
  - Preserve the selected manifest and all existing private files and credentials.
  - Correct the current input documentation.

  Validation:
  - Reproduce the incorrect precedence through all three public Make targets with synthetic inputs.
  - Verify caller precedence, selected-file use, and exclusion of the other file through the installed SDK boundary.
  - Verify rejection of a missing selected file before the child starts.
  - Pass focused checks, final local CI, and fresh automatic CI from the actual fix push.

  Progress:
  The public Make regression reproduced removal of a caller App Store Connect input.
  The SDK regression reproduced execution of the unselected file through its synthetic marker.
  The wrapper correction removes only the loop that clears inputs and extra file reader.
  The Make wrapper and integration runner checks passed.
  All 29 SDK policy cases passed, including nine new Make handoff and real SDK input capture cases.
  These cases replace lifecycle dispatch. They do not execute release, publication, or deployment.
  Independent review found no source defects.
  Complete local `make ci` passed, including all 475 browser integration cases and all 29 SDK policy cases.
  All six automatic matrix jobs and the aggregate gate passed in run `40807877503`.
  Release, publication, and deployment remain separate operations.

  Changed files:
  `Makefile`, `tests/lifecycle-entrypoint.test.mjs`, `tests/deployment/test_npm_visibility.py`, `README.md`, `docs/npm-publication.md`, and this tracker.


- [x] [B154] (P1) {B147} Preserve Go monitor receipt channels in hosted qualification
  Goal:
  Read Go monitor control receipts independently from concurrent user output.

  Evidence:
  Hosted run `40734417143` failed in `first-failure-go-check` at revision `dafc11c`.
  The combined test log placed a stdout `# go: ` fragment before the stderr failure marker.
  The qualifier then failed its receipt assertion in `tests/first-failure/frameworks.mjs`.

  Requirements:
  - Retain stdout and stderr separately at the process collection boundary.
  - Read Go monitor control receipts from stderr.
  - Keep combined output available for human diagnostics.
  - Preserve native failure events, test selection, and owned cleanup.

  Validation:
  - Reproduce the mixed-channel presentation without timing assumptions.
  - Pass the Go monitor qualification cases and applicable local checks.
  - Verify all required hosted CI jobs for the exact pushed revision.

  Progress:
  The new public process case reproduced the failed receipt assertion before the correction.
  The process collector now retains stdout and stderr separately.
  Go receipt checks read stderr. Native Go JSON checks read stdout.
  `make first-failure-go-check` and `make first-failure-node-check` passed.
  Independent review found no necessary corrections.
  Full local CI passed the Go and Node checks, static analysis, backend tests, and native mobile checks.
  It then failed B147 archive `ETARGET` recovery with Gateway v7.0.8: 17 cases passed and one failed.
  Hosted run `40741303218` tested revision `69afa4d21b0d06f8d65a5140ba68e150a8ac21fc`.
  Static checks, backend tests, Integration 1/3, and Integration 3/3 passed.
  Hosted Go receipt, native failure, resistant process, cleanup, and compiler cases passed.
  Mobile checks failed the same B147 case. Fail-fast cancelled Integration 2/3.
  The aggregate gate failed.
  Changed files: `Makefile`, `tests/first-failure/qualify.mjs`, `tests/first-failure/frameworks.mjs`, and this tracker.
  Gateway v7.0.9 passed all 20 B147 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [B153] (P1) Correct Go test monitor diagnostic capitalization
  Goal:
  Pass the required static analysis for the shared Go test monitor.

  Evidence:
  Cumulative CI for B150 and B151 passed the security audit and mobile type checks, then failed in `make lint`.
  Staticcheck reported four `ST1005` findings in `tools/testmonitor/main.go` for error strings that start with `Go`.

  Requirements:
  - Use lowercase initial words in those four error strings.
  - Preserve test selection, failure detection, and owned cleanup behavior.

  Validation:
  - Run `make first-failure-go-check`.
  - Pass `make lint` through final `make ci`.

  Resolution:
  Corrected the four error strings without changes to monitor behavior.
  `make first-failure-go-check` passed. Final CI also passed `make lint` and both Go test stages.
  The later B147 publication test failure is separate from this diagnostic correction.
  Changed files: `tools/testmonitor/main.go` and this tracker.

- [x] [B152] (P0) Correct deepmerge prototype poisoning in mobile dependencies
  Goal:
  Pass the mobile security audit with the reviewed local deepmerge correction.

  Evidence:
  The B150 security audit passed Go, browser, and client checks, then failed on GHSA-gcqx-w48m-w2h4.
  Both mobile dependency trees contain upstream `deepmerge@4.3.1`.
  Expo config and React Native CLI packages use that dependency.

  Requirements:
  - Correct the target and source assignment loops in source, CJS, and UMD files.
  - Preserve package identity and ordinary merge behavior.
  - Qualify all installed copies and actual config consumers.
  - Accept only the behavior-qualified advisory through the mobile audit adapter.
  - Preserve all other package audits and reject unknown findings.

  Validation:
  Record stock runtime failures before the correction.
  Run focused behavior and audit controls through Make.
  Regenerate native preparation and verify both dependency trees.
  Run the required security audit and cumulative CI before closure.

  Current result:
  Stock CJS, UMD, and the public Expo config merge reproduced the unsafe returned-object prototype.
  Corrected source behavior, actual consumers, and the closed audit passed in 8.776 seconds.
  The audit controls passed all 28 cases.
  Both isolated npm installation modes passed in 81.381 seconds.
  Complete `make mobile-check` passed in 47.605 seconds.
  The public copy regression failed before the exact distribution-file exceptions and passed in 5.389 seconds after the correction.
  Canonical native preparation passed in 44.976 seconds.
  Prepared tracking, preparation cases, and runtime checks passed in 3.535 seconds.
  The complete security audit passed in 21.131 seconds.
  Fresh independent review found no bypass or regression in the selected correction.
  Gateway v7.0.9 passed all 20 B147 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [B151] (P1) {B147} Correct shared Node runner errors in mobile type checks
  Goal:
  Restore the required mobile TypeScript check with the shared test runner.

  Evidence:
  The B149 component check reported TypeScript errors in the existing `scripts/native-test.mjs` changes for B148.
  The mobile metadata test imports that runner.
  The errors include the `node:test` export form, implicit types, and dynamic member access.
  The focused TypeScript check for B149 files passed.

  Requirements:
  - Correct the shared runner types and exports without changing its failure or cleanup behavior.
  - Preserve the B148 work and its public test contracts.
  - Exclude repository regressions from the prepared runtime copy.
  - Preserve package-invoked app-flow and API-boundary scripts.

  Validation:
  - Run the shared runner qualification cases.
  - Pass the complete mobile TypeScript check through `make mobile-check`.
  - Run final `make ci` after all corrections.

  Current result:
  Public preparation coverage failed before the copy filter and passed all 12 cases after the correction.
  Canonical `CI=1 make mobile-prepare-store` passed in 45.348 seconds.
  The original metadata regression passed all seven cases.
  `CI=1 make mobile-prepared-tracking-check mobile-check` passed in 10.430 seconds.
  Shared first-failure qualification passed in 3.066 seconds.
  Independent review found named test variants outside owned cancellation.
  The added public named `todo` regression reproduced execution after the first failure.
  Named variants now use the same wrapped functions as `test.skip`, `test.todo`, `test.only`, and `test.expectFailure`.
  All shared Node qualification cases passed after correction, including named variants and their ordinary behavior controls.
  Final CI passed full mobile checks, native preparation checks, and both production JavaScript bundles.

  Previous CI result:
  Final CI stopped at the B147 archive `ETARGET` recovery case with Gateway v7.0.8.
  The deployment tests passed 17 cases before that first failure.
  Gateway v7.0.9 now passed all 20 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.


  Changed files:
  `scripts/native-test.mjs`, `tests/first-failure/qualify.mjs`, and the prepared source filter and its regression coverage.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [B150] (P0) {B147} Correct the Go dependency vulnerability that blocks CI
  Goal:
  Pass the required Go security audit with the corrected HTML parser dependency.

  Evidence:
  The final B149 `CI=1 make ci` run stopped in `security-audit` at `GO-2026-6860`.
  The audit identifies `golang.org/x/net` v0.60.0 and a corrected version of v0.62.0.
  The reported call path reaches `html.Parse` through `pkg/favicon/resolver.go`.

  Requirements:
  - Update the affected Go dependency to a corrected version.
  - Preserve the current favicon behavior and repository module contract.

  Validation:
  - Verify the favicon public behavior and Go module consistency.
  - Pass `make security-audit` and final `make ci`.

  Current result:
  Favicon behavior and module consistency passed in 5.044 seconds.
  The complete security audit passed in 21.131 seconds after the B152 correction.
  The selected `golang.org/x/net` v0.62.0 correction is already present in the checkout.
  Fresh independent investigation and review found no remaining path through the reported parser vulnerability.
  Final CI passed the complete security audit, module consistency, lint, Go tests, and race checks.

  Previous CI result:
  Final CI stopped at the separate B147 archive `ETARGET` recovery case with Gateway v7.0.8.
  Gateway v7.0.9 now passed all 20 B147 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.


  Changed files: `go.mod`, `go.sum`, and this tracker.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [B149] (P1) {B150,B151} Sort mobile Trend rows by unique visit count
  Goal:
  Show the days with the most unique visits first in the mobile `Trend` section.

  Evidence:
  Reclassified from I049 after the owner confirmed the metric and bug classification.
  The owner supplied an annotated mobile screenshot on October 27, 2026.
  The visible unique visitor counts include 3, 0, 5, and 0 in date order.
  `TrendRows` in `mobile/App.tsx` displays the last ten returned rows without a sort by unique visitor count.
  Expected result: Unique visitor counts appear in descending order, with 5 before 3 in the supplied example.
  Actual result: The row with 3 unique visitors appears before the row with 5 unique visitors.

  Requirements:
  - Sort the displayed `Trend` rows by `unique_visitors`, highest first.
  - Keep each date, page view count, unique visitor count, and bar together.
  - Apply the order again after a site change, interval change, or automatic data update.
  - Preserve the aggregate analytics restrictions for sites without unique visitor counts.

  Decision:
  For equal unique visitor counts, use the latest date first.
  Preserve the existing last-ten-row window before the sort.

  Validation:
  - Supply unique visitor counts of 3, 0, 5, and 0 through the mobile app entry point.
  - Verify the displayed order is 5, 3, 0, and 0.
  - Supply different rankings for page views and unique visitors and verify the order follows unique visitors.
  - Verify equal counts, empty results, and changes to the selected site and interval.
  - Verify the visible order in an iOS simulator or Android emulator.

  Status:
  The mobile API adapter orders detailed Trend rows after validation of their unique visitor counts.
  Aggregate rows retain their date order and unavailable unique counts.
  The renderer preserves the page view values and bars.
  The new app-flow test reproduced the original order before the source change.
  All 15 app-flow scenarios and the API checks passed after the change.
  The focused TypeScript check for the changed files passed.
  Maestro checks passed in Expo Go 57 on the iPhone 18 Pro simulator with iOS 27.0.
  A visual check confirmed unique visitor counts of 5, 3, 0, and 0 with their original page view bars.
  `make mobile-prepare-store` passed and regenerated the prepared copies.
  Independent architecture review found no blocking code findings.

  Previous CI result:
  The October 28 final CI run cleared the original B150 and B151 failures.
  It stopped at B147 archive `ETARGET` recovery with Gateway v7.0.8.
  Gateway v7.0.9 now passed all 20 B147 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.


  Changed files:
  `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/scripts/test-app-flow.mjs`, and `mobile/scripts/test-api-boundaries.mjs`.
  Prepared copies and the generated Xcode project changed through `make mobile-prepare-store`.
  Canonical preparation also copied the existing B148 metadata test change.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [ ] [B148] (P0) Stop publication CI at the first test failure
  Goal:
  Stop later test work after the first actual failure while preserving diagnostics and owned cleanup.

  Evidence:
  The original native Node, Go, pytest, and Playwright entrypoints continued after a failed case.
  The original hosted matrix and auditor retained sibling jobs after failure.

  Requirements:
  - Preserve B147 and qualify the same publication CI task.
  - Use native failure events and public registration APIs.
  - Preserve test selection, ordinary concurrency, cleanup, and the original diagnostic.
  - Reject parallel stages and keep-going flags at canonical CI entrypoints.
  - Qualify exact owned worker, browser, server, and Compose cleanup.
  - Preserve all hosted matrix members and the aggregate gate.

  Validation:
  Public RED preceded the shared runner and policy corrections.
  Focused Node, browser, pytest, Playwright, matrix, Make, and Go checks passed.
  The native Go checks verified a resistant child and retained genuine compiler diagnostics.
  Canonical CI now retains these focused checks in groups with their declared tools.
  Cumulative local and automatic CI passed with Gateway v7.0.9.
  Final focused validation and Compose cleanup evidence remain pending.

- [x] [B147] (P0) Preserve npm archive visibility observation after publication
  Goal:
  Check the exact npm archive within the existing publication time limit after the version becomes visible.

  Evidence:
  Publication and version checks passed before the archive read returned `ETARGET` on October 27, 2026.
  Later public reads succeeded. The actual recovery time is unknown.
  The public policy regression found four archive attempts instead of the declared version-check policy.

  Requirements:
  - Declare the same finite policy for archive reads and version checks.
  - Preserve all request and publication time limits.
  - Preserve the initial version-read and upload policies.
  - Stop immediately for terminal authentication and permission errors.
  - Run the public policy regression in canonical Mobile CI with explicit prerequisites.

  Validation:
  Twelve cases passed and four archive cases failed before the manifest correction.
  The corrected policy passed all 16 cases with Gateway v7.0.8 and injected transport failures.
  The fixture uses the real SDK capture boundary with synthetic declared inputs.
  Qualification of archive `ETARGET` requires the Gateway release that contains B685.
  Before SDK qualification, final canonical CI stopped at this case.
  Hosted run `40741303218` and local CI failed archive `ETARGET` recovery with Gateway v7.0.8.
  Both runs passed 17 policy cases before this failure.
  Before SDK qualification, the release list identified v7.0.8 as the latest release on October 28, 2026.

  SDK qualification:
  Gateway v7.0.9 is published and installed for darwin-arm64 with lifecycle contract 4.
  The public deployment policy target passed all 20 cases in 3.92 seconds with this physical runtime.
  The public setup target passed all six scenarios with the v7.0.9 selection.
  SDK setup, test expectations, and Mobile CI documentation now select v7.0.9.
  Full local `make ci` passed with this runtime, including all 475 browser integration cases.
  The Go, Node, and browser failure controls passed with their cleanup assertions.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [B146] (P1) {B145} Preserve report navigation during the settings opening transition
  Goal:
  Close Account Settings when the operator selects all-sites reports during its opening transition.

  Evidence:
  The automatic hosted integration run found the settings dialog above the report controls.
  The report button was visible and stable, but the dialog intercepted pointer events.
  Bootstrap 5.3.3 ignores a close request during its opening transition.
  This modal source and browser case were unchanged by B145.

  Requirements:
  - Retain the modal close request until the public Bootstrap opening event completes.
  - Close the settings dialog and keep the report controls accessible.
  - Preserve normal clicks, actionability checks, and existing test timeouts.
  - Use public modal lifecycle events without private Bootstrap fields.

  Validation:
  The unmodified focused suite passed both report cases.
  Controlled transition timing reproduced the visible dialog with a normal browser click.
  The expected regression failed before the application correction. The other report case passed.
  The corrected focused suite passed both report cases with the opening transition under control.
  The modal closes after its public opening event.
  Final canonical CI passed in 705.042 seconds. All 475 browser cases passed.

- [x] [B145] (P1) Declare the hosted signing regression prerequisites
  Goal:
  Run the real SDK signing regression from a clean hosted Mobile job.

  Evidence:
  The regression originally read YAML through an undeclared transitive dependency.
  After Gateway and Java setup passed, the real SDK fixture found that bundletool was absent.

  Requirements:
  - Use a self-contained synthetic manifest for the signing regression.
  - Declare the hosted runtime and toolchain prerequisites.
  - Preserve the real SDK and generated Gradle checks.

  Validation:
  The missing dependency failed in the hosted job and an isolated local copy.
  The JSON fixture passed with no mobile dependency directories.
  The synthetic setup contract passed all six scenarios.
  The workflow audit accepts exactly six trusted action declarations, including two Python setup steps.
  The first nine public audit scenarios passed. The bundletool correction passed all eleven scenarios.
  The first canonical CI run stopped at the obsolete action count before the correction.
  The corrected canonical CI passed all 475 browser cases, backend and race tests, and native checks.
  The configured read credential installed Gateway successfully in the hosted job.
  Bundletool setup failure checks and the real official JAR qualification passed locally.
  The workflow installs bundletool 1.18.3 after Java setup and exports its managed launcher path.
  Final canonical CI passed in 705.042 seconds after the B146 correction. All 475 browser cases passed.
  Automatic hosted run `40573676180` passed all six matrix jobs and the required aggregate job.
  Its Mobile job verified the actual Linux Gateway, Java, bundletool, and generated Gradle boundary.
  New source pushes trigger hosted verification automatically. Failed jobs are not manually rerun.

- [x] [B144] (P1) Resolve the captured Android signing file from its original root
  Goal:
  Use the qualified upload key after the native SDK restores captured signing inputs.

  Observed Failure:
  The SDK restores the captured relative path after the application qualifies an absolute path.
  Gradle then selects a path under the temporary Android project and cannot find the key.

  Requirements:
  - Resolve relative captured paths against `MPRLAB_APP_ROOT` in generated Gradle configuration.
  - Preserve absolute paths and existing containment and certificate checks.
  - Verify the real SDK environment boundary and generated signing expression through public commands.

  Validation:
  The real SDK and generated Gradle regression failed before the correction.
  Relative and absolute captured paths passed after the correction.
  The canonical adapter, preparation, and tracking checks passed.
  The semantic preparation verifier passed after canonical generation.
  Final CI passed all 475 browser cases, backend and race tests, and native checks.
  Native store builds and publication remain separate operations.

- [x] [B143] (P1) Keep native build source outside VCS metadata
  Goal:
  Let Metro discover the current public source during a selected native build.

  Observed Failure:
  The adapter creates its source directory below the sealed output directory inside `.git`.
  Metro excludes VCS metadata paths, so its file map cannot discover the entry file.

  Requirements:
  - Use the OS temporary directory for the owned source stage.
  - Preserve the selected output path, signing inputs, public source, and cleanup.
  - Verify the public adapter with the actual Metro file map.
  - Compile both native JavaScript bundles from the corrected current source stage.

  Validation:
  The real Metro file map regression failed before the correction and passed after it.
  All eight public staging tests passed, including current source, private exclusions, failure status, and signal cleanup.
  Both native JavaScript bundle commands passed from the corrected current source stage.
  Final CI passed all 475 integration cases, backend and race tests, native checks, and the staging regression.
  The owned source stage and bundle output directories were removed after validation.
  Native store builds and publication remain separate operations.

- [x] [B142] (P1) Select the Android compiler policy
  Goal:
  Use the selected Kotlin execution policy in each generated Android launcher.

  Observed Failure:
  The public launcher omits the selected compiler strategy. The generated JVM options retain 512 MiB of metaspace.

  Requirements:
  - Supply `-Pkotlin.compiler.execution.strategy=in-process` from the generated launcher.
  - Set `MaxMetaspaceSize=1g` through canonical preparation.
  - Keep the heap, parallel execution, workers, ABI selection, and release signing unchanged.
  - Verify launcher arguments and repeated preparation through public commands.

  Validation:
  The real launcher regression failed before the source correction.
  Canonical preparation and launcher tests passed after the correction.
  The second preparation restored the metaspace limit and kept custom heap and worker values.
  Final CI passed with all 475 browser and API scenarios, backend tests, race checks, and native checks.
  Store artifacts and publication remain separate operations.

- [x] [B141] (P0) Use the iOS scene lifecycle
  Goal:
  Start the current application on iOS 27 after a build with Xcode 27.

  Observed Failure:
  The canonical Expo generator produces no scene manifest or factory provider.

  Requirements:
  - Select the supported Expo scene option in source config.
  - Preserve native source dependencies and store signing inputs.
  - Verify the generated scene manifest and factory provider through Expo CLI.
  - Regenerate native output and pass final CI.

  Validation:
  The real Expo generator regression failed before the source correction.
  Canonical preparation and final scene CI passed.
  All 475 browser and API scenarios, backend tests, race checks, and native checks passed.
  Production delivery remains a separate operation.

- [x] [B140] (P1) Disclose retained feedback network metadata
  Goal:
  Describe feedback IP and User-Agent data separately from transient count and font transport data.

  Observed Failure:
  The public privacy page omitted feedback IP and User-Agent fields that the normal feedback endpoint stores.

  Requirements:
  - Include retained feedback metadata in the public policy and applicable data inventory.
  - Apply the existing feedback retention and deletion policy to these fields.
  - Verify the rendered disclosure through the public browser entry point.

  Validation:
  The new public regression failed before the correction and passed after the correction.
  Final `make ci` passed, including all 475 integration scenarios and the new public privacy test.
  Backend race, dependency, mobile, and native adapter checks passed.
  Production delivery remains a separate operation.

- [x] [B139] (P0) Resolve captured Android signing inputs before certificate verification
  Goal:
  Use manifest-selected signing inputs when the process has no signing values.

  Observed Failure:
  The public signing command rejected the captured-only fixture before the native builder.
  The adapter read its process environment before Gateway supplied the captured private inputs.

  Requirements:
  - Resolve the four signing values through Gateway's private environment operation.
  - Use the selected private root for the keystore.
  - Preserve the registered upload certificate check.
  - Reject invalid responses without private values in diagnostics.

  Validation:
  The captured-only regression failed before the correction.
  Twelve signing scenarios passed after the correction.
  The cases include conflicting process values, invalid paths, wrong certificates, and invalid provider responses.
  Final `make ci` passed on the frozen source, including all 474 browser integration scenarios.
  Go race, dependency audit, native bundle, and strict mobile type checks passed.

- [x] [B138] (P1) Use the installed Gateway lifecycle command
  Goal: Run the lifecycle wrappers without a sibling Gateway checkout.
  Requirements: Preserve private input preparation. Pass the exact Git root and close standard input.
  Validation: The isolated public Make tests reproduced the missing sibling error before the correction.
  Installed command, exact root, private input, closed input, and failure status checks passed for all three phases.
  The mobile config check rejected its obsolete sibling requirement. The corrected installed command check then passed.
  Canonical preparation passed. Final `CI=1 make ci` passed all 474 browser and API scenarios, Go race checks, and mobile checks.
  Resolution: The wrappers select the installed Gateway and preserve application private input preparation.
  Changed files: `Makefile`, `tests/lifecycle-entrypoint.test.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `README.md`, and this tracker.
  Generated files: The canonical mobile preparation records, prepared config validator, and Xcode project.

- [x] [B137] (P1) Declare complete local configuration audit inputs
  Goal: Run static checks without private runtime inputs.
  Requirements: Declare a separate local audit fixture with an explicit trusted proxy.
  Validation: The clean public Make command reproduced the hosted missing-proxy error before the correction.
  Both root Compose audits passed after the correction. The command rejects absent proxy trust despite a process environment value.
  Final `CI=1 make ci` passed all 474 browser and API scenarios, Go race checks, and mobile checks.
  Resolution: Root Compose declares `tests/configs/loopaware.local.env` with a documentation-only proxy address.
  The private runtime input and dynamic integration proxy trust remain separate.
  Changed files: `docker-compose.yml`, `tests/configs/loopaware.local.env`, `cmd/configaudit/clean_checkout_test.go`, `README.md`, and this issue tracker.

- [x] [B136] (P1) Install test dependencies before the resource theme test
  Goal: Run the resource theme test from a clean integration shard.
  Requirements: Install the locked test dependencies before browser installation and the Node test.
  Validation: The public Make target failed in a temporary directory without installed dependencies.
  Automatic package installation was disabled. The test passed after the dependency prerequisite was added.
  The existing runner checks and real resource page browser test passed.
  Final `CI=1 make ci` passed all 474 browser and API scenarios, Go race checks, and mobile checks.
  Resolution: `tests-install` supplies locked dependencies before the resource theme test and JavaScript checks.
  Canonical mobile preparation updated the Makefile receipt. The migration document identifies current assets and historical evidence.
  Changed files: `Makefile`, `tests/resource-theme-command.test.mjs`, `README.md`, `docs/mpr-ui-migration.md`, and this issue tracker.
  Generated files: `mobile/prepared/source-preparation.json`, `mobile/prepared/native-preparation.json`, and `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`.

- [x] [B135] (P1) Keep the integration network separate from existing services
  Goal: Start the isolated integration stack without a subnet collision.
  Requirements: Use one validated private network prefix for the subnet, proxy address, and trusted proxy.
  Validation: Reproduced the conflict with an existing `172.30.0.0/16` Docker network. Public runner and compose checks passed.
  Resolution: One validated prefix drives the test subnet and proxy trust. The production audit uses a separate fixture.
  Final `CI=1 make ci` passed, including all 474 browser and API scenarios.

- [x] [B134] (P1) {B133} Keep deployment tests outside the manifest directory.
  Goal: Satisfy the selected application manifest envelope.
  Requirements:
  - Move the deployment tests to `tests/deployment`.
  - Execute the installed envelope assertion against the actual tracked paths.
  - Verify rejection of an additional tracked deployment file.
  - Correct the documented test command.
  Validation: Gateway v6.0.4 rejected both test files beneath `.mprlab/deploy` during release.
  B133 checked controller acceptance but did not execute the Ansible envelope assertion.
  The new Ansible test reproduced the exact envelope rejection before the file moves.
  All ten deployment tests passed after the moves.
  The actual Git index now contains only `.mprlab/deploy/resources.yml` beneath `.mprlab/deploy`.
  Final `CI=1 make ci` passed, including all 474 browser and API scenarios.
  Independent review found no actionable defects.
  Governor reported the same twelve existing template differences.
  The changed prose passed the language checks and scoped review.
  Resolution: Deployment tests now reside outside the reserved manifest directory.
  No release, publication, or deployment operation was run.
  Changed Files: `tests/deployment/Makefile`, `tests/deployment/test_npm_visibility.py`, `docs/npm-publication.md`, and `.mprlab/ISSUES.md`.
  The two test files moved from `.mprlab/deploy/tests`.

- [x] [B133] (P1) {B132} Use a finite attempt limit for npm version verification.
  Goal: Accept the npm verification policy at the lifecycle manifest boundary.
  Requirements:
  - Replace the zero attempt limit with a finite count that covers the existing four-hour time limit.
  - Verify the manifest through the installed lifecycle entry point.
  - Preserve delayed success, time limits, and terminal authentication errors.
  - Run commands without terminal input or interactive prompts.
  Validation: Gateway v6.0.4 rejected `app_publish.npm.version_verify` before release on October 15, 2026.
  Its manifest validator requires a finite attempt limit.
  The seven B132 tests still pass because their prepared policy input omits this validation boundary.
  The new controller check reproduced the exact rejection before the manifest correction.
  The correction uses `attempt_limit: 1443` with the existing intervals and time limits.
  Attempt 1443 would occur after four hours, so the time limit stops observation first.
  All eight deployment tests passed with Gateway v6.0.4.
  The controller accepted the unchanged application manifest in an independent Git fixture with a local origin.
  The injected Ansible child reported its arguments without executing the plan.
  The zero-limit case failed before child execution.
  Initial and final `CI=1 make ci` passed, including all 474 browser and API scenarios.
  Independent review found no actionable defects.
  Governor reported the same twelve existing template differences, with no new differences or warnings.
  The changed prose passed the language checks and scoped review.
  Resolution: The manifest now passes controller validation and preserves the four-hour verification time limit.
  No release, publication, or deployment operation was run.
  Changed Files: `.mprlab/deploy/resources.yml`, `.mprlab/deploy/tests/Makefile`, and `.mprlab/deploy/tests/test_npm_visibility.py`.
  `docs/npm-publication.md` and `.mprlab/ISSUES.md` also changed.

- [x] [B132] (P1) Wait for the accepted npm version until the publication time limit.
  Goal: Verify the npm version after the registry completes publication.
  Requirements:
  - Remove the four-attempt limit only for `app_publish.npm.version_verify`.
  - Preserve the existing intervals and publication time limit.
  - Stop on terminal errors and the earlier operation or parent time limit.
  - Verify the behavior with the installed Gateway and controlled provider responses.
  Validation: npm accepted version `1.1.8` with HTTP 202 on October 13, 2026.
  Verification stopped after four attempts at 23:26:38 PDT.
  npm made the version available at 23:27:36 PDT. Its archive matches the submitted archive.
  The manifest supplied only four attempts within its four-hour publication time limit.

  The deployment integration test reproduced the four-attempt failure before the manifest correction.
  The initial correction used `attempt_limit: 0` and the remaining four-hour publication time limit.
  The existing intervals and other operation limits remain unchanged.
  All seven deployment checks passed with installed Gateway v6.0.3.
  These checks use the actual Gateway action, policy resolver, and retry CLI with controlled provider responses and time.
  They verify delayed success, both time limits, terminal authentication errors, and the other operation limits.

  Initial `make ci` passed 473 browser and API scenarios.
  One existing test timed out on `GET /config-ui.yaml` at `shared-ui-migration.spec.js:18`.
  Final `make ci` passed, including all 474 browser and API scenarios.
  The earlier timeout did not recur. No browser test or application source changed.
  The Ansible argument checks accepted the field types but omitted the controller manifest validator.
  Independent review found no defects. The changed prose passed the language checks and scoped review.
  Governor reported the same twelve existing template differences, with no new differences or warnings.
  Resolution: The initial change passed downstream tests but failed controller validation during release.
  B133 supplies a finite attempt limit and adds controller coverage.
  No release, publication, or deployment operation was run for this correction.
  Changed Files: `.mprlab/deploy/resources.yml`, `.mprlab/deploy/tests/Makefile`, and `.mprlab/deploy/tests/test_npm_visibility.py`.
  `docs/npm-publication.md` and `.mprlab/ISSUES.md` also changed.

- [x] [B131] (P2) Keep the sign-in button disabled until the new login completes.
  Goal: Keep the sign-in button disabled until the current Google login completes.
  Requirements:
  - Prevent an older sign-in attempt from changing the current authentication state.
  - Do a test of fresh login, delayed report data, site selection, sign-out, and a second Google login.
  - Update the prepared mobile files and pass `make ci`.
  Validation: Review found that an older sign-in handler can clear the busy state during a newer login.
  The existing delayed-report test starts from session restoration and does not test this handler.
  The new app-flow test reproduced the enabled sign-in button while the second Google prompt remained open.
  Each sign-in attempt now has a version. Sign-out increases this version.
  Only the current attempt can set its result, error, or busy state.
  Ten app-flow scenarios, mobile API checks, and TypeScript validation passed.
  The app-flow tests use real React components and a local HTTP server with an injected Google prompt.
  `make mobile-prepare-store` and final `make ci` passed.
  CI includes Go tests, race checks, both mobile JavaScript bundles, and 474 browser and API scenarios.
  The prepared source and native file records match the current files.
  Review found no defects in the correction.
  Governor reported twelve existing template differences in unchanged files.
  The changed prose passed the mechanical language checks and the scoped language review.
  Resolution: An old login cannot enable the sign-in button during a newer Google login.
  Changed Files: `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, and their prepared copies.
  The preparation records, generated Xcode project, and `.mprlab/ISSUES.md` also changed.

- [x] [B129] (P1) {B130} Keep successful mobile login separate from dashboard errors.
  Goal: Show the authenticated dashboard after successful Google login, even when a data request fails.
  Requirements:
  - Set authenticated state before dashboard data requests.
  - Show dashboard errors inside the authenticated screen.
  - Preserve the selected site when its data request fails.
  - Verify login, session restoration, authentication rejection, and aggregate analytics through app-flow tests.
  Validation: The reported iOS flow completed native Google login and two `/api/me` requests with HTTP 200.
  Four detailed analytics requests then returned HTTP 409 for an aggregate site.
  The installed app remained on the login screen after these errors.
  Current source already excludes these requests for aggregate sites.
  Initial `make ci` stopped because the Go vulnerability source returned HTTP 503.

  The app-flow test reproduced the login screen after successful authentication and a dashboard HTTP 409 response.
  The correction sets authenticated state before data requests and preserves the site selection after a dashboard error.
  Nine app-flow scenarios passed through real React components and a local HTTP server with injected native provider boundaries.
  The scenarios include aggregate analytics, session restoration, rejected authentication, and delayed dashboard and site-list responses.
  The delayed-dashboard test also reproduced unavailable account-wide report data after early site selection.
  The correction separates account-wide report requests from selected-site requests.
  Report errors preserve loaded site data. A delayed report cannot replace data from a newer session.
  The delayed site-list scenario failed when its stale-response guard was removed.
  Mobile API checks and TypeScript validation passed.

  `make mobile-prepare-store` and `make mobile-release-check` passed.
  The iOS and Android production JavaScript bundles compile. The prepared source and native file records match.
  Review found no defects after the report correction.
  Governor reported twelve existing template differences in unchanged files.
  The changed prose passed the mechanical language checks and the scoped language review.

  B130 removed the Go security blocker. Full CI passed with 474 browser and API scenarios.
  Final `make ci` passed after the report correction and native preparation.
  Resolution: Successful login remains authenticated after data errors, and site selection preserves account-wide report results.
  Store publication remains separate. The installed app requires an updated build.

  Changed Files: `Makefile`, `mobile/App.tsx`, `mobile/package.json`, `mobile/package-lock.json`, and `mobile/scripts/test-app-flow.mjs`.
  The corresponding prepared files, native preparation records, generated Xcode project, and `.mprlab/ISSUES.md` also changed.

- [x] [B130] (P1) Update Go dependencies that block CI.
  Goal: Pass the repository security audit with corrected Go versions.
  Requirements:
  - Update the Go toolchain and container build input to a corrected version.
  - Update the affected Go module versions.
  - Keep the Go analyzer versions compatible with the selected toolchain.
  - Pass `make security-audit` and `make ci`.
  Validation: The B129 CI run reports eleven reachable vulnerabilities in Go 1.27.1 and `golang.org/x/net` v0.58.0.
  The audit identifies Go 1.27.2 and `golang.org/x/net` v0.60.0 as corrected versions.

  The initial `make ci` run reproduced all eleven vulnerabilities.
  Go 1.27.2 and `golang.org/x/net` v0.60.0 remove these reachable vulnerabilities.
  The container uses the official Go 1.27.2/Alpine 3.24 digest. Its build and CLI smoke test passed.
  The first final CI run stopped because Staticcheck v0.8.1 could not read the new compiler data.
  Staticcheck v0.8.2 can read this data format. The Makefile keeps all selected checks.

  `make security-audit`, `make lint`, `make mobile-prepare-store`, and final `make ci` passed.
  Full CI includes Go tests, race checks, mobile checks, and 474 browser and API scenarios.
  The Go audit reports zero reachable vulnerabilities. All three npm audits report zero vulnerabilities.
  Review found no defects in the B130 changes. The preparation records match the current files.
  Governor reported twelve existing template differences in unchanged files.
  The changed prose passed the mechanical language checks and the scoped language review.

  Resolution: Corrected Go dependencies and the compatible analyzer remove the CI failures.
  Changed Files: `go.mod`, `go.sum`, `Dockerfile`, `scripts/audit-container-bases.sh`, `Makefile`, `README.md`, and `.mprlab/ISSUES.md`.
  `mobile/prepared/source-preparation.json`, `mobile/prepared/native-preparation.json`, and the generated Xcode project also changed.

- [x] [B128] (P0) Exclude the deployment manifest from mobile preparation inputs.
  Goal: Accept the release copy when Gateway serializes the deployment manifest without changes to its values.
  Requirements:
  - Record only the source inputs for mobile preparation.
  - Preserve byte validation for mobile source files and native files.
  - Regenerate the prepared files through `make mobile-prepare-store`.
  - Verify the release copy behavior through the preparation integration test.
  Validation: Release `v1.1.6` failed with `Stale native preparation: .mprlab/deploy/resources.yml` before Android compilation.
  The committed manifest matches the source record. GitHub CI run `37723851487` passed for the unchanged source.
  Gateway replaced the manifest YAML with equivalent JSON in the retained release copy.
  Only the deployment manifest differs from the 163 recorded source inputs.
  Native project generation does not use this manifest.

  The new integration test reproduced the stale-manifest error before the source selection change.
  After the correction, manifest serialization and repository relocation passed.
  The verifier still rejected changes to application code, app config, the Makefile, and native Gradle files.
  `make mobile-preparation-check` and `make mobile-prepare-store` passed.
  Independent review confirmed that all 162 source files and 226 native files match their records.
  The generated Xcode project contains equivalent objects and settings.
  Governor reported twelve existing template differences in unchanged files. The changed issue text passed the language checker.
  Final `make ci` passed, including all 474 browser and API integration scenarios.
  Independent code review found no defects.
  Resolution: Mobile preparation excludes the deployment manifest and preserves byte validation for its actual source inputs.
  The retained `v1.1.6` release inputs remain unchanged. The correction requires a release copy of the updated source.
  Changed Files: `mobile/scripts/preparation-sources.mjs`, `mobile/prepared/scripts/preparation-sources.mjs`,
  `mobile/prepared/source-preparation.json`, `mobile/prepared/native-preparation.json`,
  `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`, `tests/mobile/preparation.mjs`, and `.mprlab/ISSUES.md`.

- [x] [B127] (P0) Start the integration TAuth service with its current database contract.
  Goal: Complete integration startup with the published TAuth image.
  Requirements:
  - Use a dedicated service config and synthetic console fixture for integration tests.
  - Complete console bootstrap before TAuth startup with the same database, encryption key, and image.
  - Verify TAuth health before browser and API scenarios start.
  - Preserve the isolated database cleanup and existing application authentication tests.
  Validation: GitHub CI run `37720360859` failed in integration shard 3 before the browser tests started.
  TAuth rejected the shared `tenants` YAML field with `config.invalid_config_file`.
  The published TAuth contract requires a database encryption key and console bootstrap.
  Independent review confirmed that the existing tests need no application tenants in TAuth.

  The first bootstrap fixture used two origins and different console cookie names. TAuth rejected that fixture.
  The corrected fixture uses one origin and the reserved console cookie names.
  Service startup then rejected the unused CORS origin. The service and console now use `http://localhost:8090`.
  Compose validation, config audit, and integration runner checks passed.

  GitHub CI run `37722071639` passed for commit `f0f793ba9c14d7b7201a4258bf86ef1eaf313ca5`.
  All three shards confirmed successful bootstrap and healthy TAuth before the scenarios started.
  All 474 browser and API scenarios passed.
  Resolution: The integration stack uses the current TAuth bootstrap contract and its `/health` endpoint.
  Changed Files: `tests/docker-compose.yml`, `tests/configs/tauth-service.yml`, `tests/configs/tauth-service.env`, `tests/configs/tauth-console.yml`, and `.mprlab/ISSUES.md`.

- [x] [B126] (P0) Correct the mobile dependencies that block release CI.
  Goal: Pass the mobile security audit with corrected dependency versions.
  Requirements:
  - Update compression, joi, shell-quote, and source-map-js to corrected releases.
  - Preserve the current Expo and React Native versions.
  - Regenerate the prepared mobile project through `make mobile-prepare-store`.
  - Pass the security audit and full CI.
  Validation: Initial `make ci` reproduced four mobile dependency findings at commit `02c9ca9b54e902e4e0b5aac97c492aadf2c1b776`.
  The findings affect compression 1.8.1, joi 17.13.7, shell-quote 1.10.0, and source-map-js 1.2.1.
  Release stopped before publication and deployment.

  The source and prepared projects now resolve compression 1.8.2, joi 17.13.8, shell-quote 1.11.0, and source-map-js 1.2.2.
  `make mobile-update-dependencies mobile-check mobile-prepare-store` and `make security-audit` passed.
  All npm audits report zero vulnerabilities.
  Final local `make ci` passed build, lint, Go tests, and race detection.
  The Docker container check then failed with `meta.db: read-only file system`.
  Independent review confirmed equivalent Xcode project objects and matching preparation records.

  Local mobile bundle, preparation, adapter, native, metadata, and Android config checks passed.

  GitHub CI run `37722071639` passed after the separate B127 integration correction.
  The run completed all container, mobile, backend, and integration checks.
  Resolution: Both mobile dependency locks contain the four corrected releases. All npm audits pass.
  The local Docker metadata database still rejects writes. That host requires recovery before local release CI can finish.
  Changed Files: The mobile package declarations, dependency locks, and override validators in both source and prepared projects.
  The prepared Xcode project, both preparation records, and `.mprlab/ISSUES.md` also changed.

- [x] [B125] (P0) Preserve the selected widget input after the panel opens.
  Goal: Keep message text in the message field during widget submission.
  Requirements:
  - Focus the contact field once when the panel opens.
  - Preserve later user focus changes.
  - Remove delayed focus attempts that can move text to another field.
  - Verify delayed focus through the real widget page with controlled `requestAnimationFrame` calls.
  Validation: Full CI passed 472 scenarios and failed the widget submission success scenario.
  The contact field contained `widget@example.comWidget feedback` after the test filled the message field.
  All 19 scenarios passed in the unchanged widget recheck.
  The deterministic regression then failed because the queued call moved focus from the message field to the contact field.

  After the correction, the regression and all 19 selected widget scenarios passed.
  Final `make ci` passed, including all 474 browser and API scenarios.
  Independent review found no correctness issues.
  Resolution: The widget uses one immediate focus call and preserves later input selection.
  Changed Files: `web/widget.js`, `tests/specs/widget-integration.spec.js`, and `.mprlab/ISSUES.md`.

- [x] [B124] (P0) Regenerate native preparation after the manifest change.
  Goal: Use the current production manifest in the prepared source record.
  Requirements:
  - Regenerate the prepared inputs through `make mobile-prepare-store`.
  - Keep the current build adapters, application identifiers, and store destinations.
  - Verify the prepared source and native files through the mobile release gate.
  Validation: CI rejected the prepared source record with `Stale native preparation: .mprlab/deploy/resources.yml`.
  B122 changed the manifest after the recorded preparation.
  `make mobile-prepare-store` and `make mobile-release-check` passed after regeneration.
  The generated Xcode project changed only object identifiers and order.
  The source record changed only for the production manifest. The native record changed only for the Xcode project.

  Final `make ci` passed, including all 474 browser and API scenarios.
  Independent review confirmed equivalent project objects and references.
  Resolution: Both preparation records match the current inputs.
  Changed Files: `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`,
  `mobile/prepared/source-preparation.json`, `mobile/prepared/native-preparation.json`, and `.mprlab/ISSUES.md`.

- [x] [B123] (P0) {B124} Check the current manifest fields in the config-audit test.
  Goal: Accept the current versionless manifest in the repository CI gate.
  Requirements:
  - Include `ci`, `defaults`, and `operations` in the expected manifest keys.
  - Keep the checks that reject `schema_version`, resource identity fields, and the obsolete mobile publication field.
  - Keep the production manifest unchanged.
  Validation: Initial `make ci` failed in `TestSelectedApplicationManifestUsesVersionlessContract`.
  The test expected three fields. The current manifest contains six fields after B122.
  `make test-unit` passed after the correction.
  Final `make ci` passed, including all 474 browser and API scenarios.
  Independent review found no correctness issues.

  Resolution: The assertion uses the six current manifest fields and preserves the obsolete-contract checks.
  Changed Files: `cmd/configaudit/main_test.go` and `.mprlab/ISSUES.md`.

- [x] [B122] (P0) Declare execution policy in the production manifest.
  Goal: Prepare the manifest with the execution policy from this repository.
  Requirements:
  - Declare enabled CI with the `make ci` command in the existing versionless manifest.
  - Declare default timeouts and lifecycle deadlines.
  - Declare the required provider observation policies.
  - Keep the current resources, build adapters, identifiers, and store destinations.
  Validation: The initial release planner rejected the absent `ci` field.
  The manifest now declares CI, default timeouts, lifecycle deadlines, and provider polling policies.
  The release deadline is 30 minutes. The publication deadline is four hours. The deployment deadline is 20 minutes.
  All original resource declarations remain unchanged.

  Independent review found no absent execution-policy requirements for the current resources.
  Changed prose passed the scoped language review. `git diff --check` passed.
  The Governor check retains the 12 initial managed-file differences.

  Resolution: The requested manifest preparation was completed.
  Gateway B612 records the separate collection validation defect. Full lifecycle validation must wait for that correction.
  Native builds and provider operations have not verified the declared deadlines.
  Changed Files: `.mprlab/deploy/resources.yml` and `.mprlab/ISSUES.md`.

- [x] [B121] (P1) Send the current mobile build request to Gateway.
  Goal: Start the selected native build with the current request contract.
  Requirements:
  - Send schema version 3 for Android and iOS.
  - Remove the obsolete `preparation_manifest` field.
  - Preserve the source verification script and native exit status.
  - Regenerate the prepared source and verify both public adapter paths.
  Validation: Gateway v5.0.2 rejected the selected Android request with an unknown-field error.
  The adapter sent schema version 2 and the obsolete field.
  The successful PR #393 CI result applies to the unchanged initial source.
  The public adapter regression failed because the emitted schema version was 2.
  Both public platform checks passed after the correction.
  Installed Gateway v5.0.2 accepted the emitted Android and iOS requests before the intentional build intent rejection.
  This check stopped before signing inputs and native tools.
  `make mobile-prepare-store` passed. Both preparation records match current build inputs.
  The generated Xcode project changed only object identifiers and order.
  Final `make ci` passed, including all 473 browser and API scenarios.
  The independent architect review found no remaining issues.
  Resolution: Both platform requests use schema version 3 without the obsolete field.
  The source verification script and native exit status remain unchanged.
  Changed Files:
  `mobile/scripts/build-store-artifact.mjs`, `tests/mobile/ios-release.mjs`, `tests/mobile/android-signing-source.mjs`,
  the prepared adapter, the prepared iOS project, both preparation records, and `.mprlab/ISSUES.md`.

- [x] [B120] (P0) Bound recursive pattern processing in the mobile dependency.
  Goal: Pass the security audit with corrected braces depth limits.
  Requirements:
  - Preserve Expo SDK 57 and React Native 0.86.
  - Reject excessive nesting in patterns and caller-supplied AST inputs.
  - Bound the parent traversal used for AST expansion.
  - Preserve valid pattern compilation and expansion through the actual dependency paths.
  - Verify both the source and prepared dependency trees.
  Validation: Initial `make ci` reproduced 25 high-severity findings from `braces@3.0.3`.
  The upstream advisory has no published correction. Upstream PR #72 proposes limits in the parser and recursive walkers.
  The public compile regression exhausted the call stack with an 8001-character pattern before the correction.
  A second regression detected the upstream proposal's change to stringify escaping. The local correction preserves the original behavior.
  The focused security and mobile checks passed. All three npm audits report zero vulnerabilities.
  `make mobile-prepare-store` passed and regenerated native preparation.
  Final `make ci` passed, including all 473 browser and API scenarios. The independent architect review found no remaining issues.
  Resolution: Each Metro and CLI dependency path uses the local Braces correction.
  The public gate verifies depth limits, AST cycles, valid patterns, and both prepared and source dependency trees.
  Changed Files:
  `Makefile`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/scripts/audit-braces-security.mjs`,
  `mobile/vendor/braces/`, their prepared copies, the prepared iOS project, both preparation records, and `.mprlab/ISSUES.md`.

- [x] [B119] (P0) Reject malformed RSA signature metadata in the Expo dependency.
  Goal: Pass the security audit with corrected RSA signature verification.
  Requirements:
  - Reject extra elements and invalid NULL parameters in the nested DigestAlgorithm sequence.
  - Preserve valid signature verification and Expo certificate operations.
  - Resolve both Expo dependency paths to the corrected package.
  - Verify the correction through the public verifier and the repository CI targets.
  - Regenerate native preparation from the current dependency sources.
  Validation: Initial `make ci` reproduced four high-severity findings from `node-forge@1.4.0`.
  The upstream advisory has no published correction. Upstream PR #1152 contains a proposed nested element-count check.
  The public verifier regression failed because Expo accepted an extra nested element.
  After the correction, both Expo consumers reject malformed signatures and preserve valid certificate operations.
  `make security-audit` and `make mobile-check` passed. All three npm audits report zero vulnerabilities.
  `make mobile-prepare-store` passed and regenerated the native preparation records.
  Final `make ci` passed, including all 473 browser and API scenarios. The independent architect review found no remaining issues.
  Resolution: Both Expo consumers use the local Forge correction. Expo remains at SDK 57.
  The security gate tests the source and prepared dependency trees.
  Changed Files:
  `Makefile`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/scripts/audit-node-forge-security.mjs`,
  `mobile/vendor/node-forge/`, their prepared copies, the prepared iOS project, both preparation records, and `.mprlab/ISSUES.md`.

- [x] [B118] (P0) Validate the current Gateway manifest and native preparation.
  Goal: Pass CI after the Gateway resource-map migration.
  Requirements:
  - Use resource maps in the manifest test.
  - Exclude agent guides from native source inputs.
  - Preserve checks for changed application and native files.
  - Update the vulnerable dependency overrides and their validator.
  - Regenerate native preparation through the repository target.
  Validation: The original manifest test rejected resource maps.
  The new preparation test failed when an agent guide changed.
  The corrected tests passed. Final `make ci` passed all 473 browser and API scenarios.
  Resolution: The manifest test uses maps. The preparation records contain current build inputs.
  The dependency audits pass with the corrected joi and brace-expansion versions.

- [x] [B117] (P1) Correct the Pinguin test configuration
  Goal:
  Start the notification service for the integration suite.
  Requirements:
  - Remove the rejected `grpcAuthToken` and `tenants` config fields.
  - Remove their unused environment variables from the examples and test fixture.
  - Verify API health before browser tests start.
  - Show service logs when startup fails.
  Validation:
  GitHub run `36172557403` stopped after repeated browser timeouts.
  The local API run reproduced the Pinguin config rejection and API connection failure.
  The initial CI run stopped because the concurrent diagnostic run held the integration lock.
  The runner regression failed before the correction. After the correction, the runner checks and all 125 API tests passed.
  Final `make ci` passed, including all 473 browser and API scenarios.
  The final log is `/tmp/loopaware-b117-final-ci.log`.
  Resolution:
  The config uses the current Pinguin schema. The runner waits for API health and shows service logs when startup fails.
  Changed Files:
  `configs/config.pinguin.yml`, `configs/.env.pinguin.example`, `configs/.env.pinguin.computercat.example`, `tests/configs/pinguin.env`,
  `tests/scripts/run-integration.sh`, `tests/scripts/test-integration-runner.sh`, and `.mprlab/ISSUES.md`.

- [x] [B116] (P1) {B117} Preserve the reported traffic source.
  Goal:
  Use the page referrer for traffic attribution.
  Requirements:
  - Store the explicit `referrer` query value, including an empty value.
  - Use the `Referer` header for origin checks and the page URL only.
  - Keep campaign parameters in the stored page URL.
  Validation:
  - Verify external and direct visits through the HTTP collector and database.
  - Verify the request header cannot replace the page referrer.
  The focused HTTP tests pass after the correction.
  Final `make ci` passed after B117, including all 473 browser and API scenarios.
  Resolution:
  The collector preserves the reported traffic source. B117 removed the CI blocker.

- [x] [B115] (P1) Preserve the order of traffic report saves.
  Goal:
  Keep the last selected sites after consecutive report changes.
  Requirements:
  - Serialize report writes and prevent old responses from replacing new edits.
  - Verify delayed requests through the real browser and API.
  Deliverables:
  - Updated `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, and `tests/package.json`.
  Validation:
  Hosted run `34544340737` saved zero sites after Clear and Select all. The other 471 browser and API tests passed.
  The delayed-save regression failed with two overlapping writes. Both focused browser cases passed after the correction.
  Final `make ci` passed, including all 473 browser and API tests.
  Resolution:
  Report writes now run in order. Old responses cannot replace newer edits.

- [x] [B114] (P1) Configure a portable JDK for signing tests
  Goal:
  Signing integration tests must use the configured JDK on macOS and Ubuntu.

  Evidence:
  GitHub Actions run `34450755662` failed because the test used the macOS Android Studio path on Ubuntu.
  The focused target reproduced the failure with a valid `JAVA_HOME` and an absent Android Studio path.

  Requirements:
  - Supply the test JDK through the Make target.
  - Install an explicit JDK in the Ubuntu workflow.
  - Keep the actual keytool certificate verification.
  - Verify focused tests, local CI, and hosted CI.

  Validation:
  The existing local CI result applies to the unchanged source before this correction.
  `make mobile-cloud-check` first failed with a valid `JAVA_HOME` and an absent Android Studio path.
  The same command passed all eight signing cases after correction.
  The logs are `/tmp/loopaware-b114-red.log` and `/tmp/loopaware-b114-green.log`.
  `make mobile-prepare-store` regenerated the recorded Makefile digest and passed its validation.
  The generated Xcode configuration did not change. Only object identifiers and object order changed.
  Final local `make ci` passed, including native validation, backend tests, race tests, and 472 browser and API scenarios.
  The final log is `/tmp/loopaware-b114-final-ci.log`.
  GitHub Actions run `34455263165` passed on Ubuntu with Temurin 21. All eight signing cases and 472 browser and API scenarios passed.
  The hosted log is `/tmp/loopaware-b114-hosted-success.log`.
  The language review found no errors in the changed prose. The Governor check found existing differences in nine unchanged files.

  Resolution:
  The Make target supplies `JAVA_HOME` to the signing tests. The Ubuntu workflow installs Temurin 21 through a pinned GitHub action.
  The test supplies that JDK to the release adapter and keeps actual certificate verification.

  Changed Files:
  `Makefile`, `.github/workflows/ci.yml`, `scripts/audit-github-workflow.py`, `tests/mobile/android-signing-source.mjs`, and `.mprlab/ISSUES.md`.
  Prepared output: `source-preparation.json`, `native-preparation.json`, and `ios/LoopAware.xcodeproj/project.pbxproj` under `mobile/prepared/`.

- [x] [B113] (P1) Resolve Android signing files from the selected checkout
  Goal:
  The Android release adapter must read private files from the selected checkout.

  Evidence:
  The configured keystore exists under the checkout signing directory.
  The adapter uses its source snapshot as the root for private file validation.
  The release stops with `Signing input LOOPAWARE_ANDROID_KEYSTORE must identify a nonempty file under configs/signing/.`.

  Requirements:
  - Use `MPRLAB_APP_ROOT` for private file resolution.
  - Keep the registered certificate identity in the source snapshot.
  - Reject absent or relative checkout roots and invalid signing files.
  - Verify the release adapter with a separate checkout and source snapshot.
  - Regenerate prepared output from the corrected source.

  Validation:
  The successful CI receipt applies to source commit `e488a0346e79df90df0a5e04f072206a55d5fd7d` before this change.
  Before correction, the new adapter test reproduced the reported signing error.
  After correction, `make mobile-cloud-check` passed all eight signing cases and the existing cloud adapter checks.
  A read-only operation with the actual JDK keytool verified the configured keystore against the registered certificate identity.
  `make mobile-prepare-store` passed and regenerated the prepared project.
  The generated Xcode project changed only its object identifiers and object order.
  The logs are `/tmp/loopaware-b113-red.log`, `/tmp/loopaware-b113-green.log`, and `/tmp/loopaware-b113-preparation.log`.
  Final `make ci` passed, including native validation, backend tests, race tests, and 472 browser and API scenarios.
  The final log is `/tmp/loopaware-b113-ci.log`.
  The language review found no errors in the changed prose. The Governor check found existing differences in nine unchanged files.

  Resolution:
  The adapter uses the absolute `MPRLAB_APP_ROOT` for private signing files and the source snapshot for the registered certificate identity.
  Separate-root integration tests exercise the adapter with the actual JDK keytool and an injected native builder.
  Private configuration and signing files did not change. The release was not rerun.

  Changed Files:
  `mobile/scripts/android-signing.mjs`, `mobile/scripts/build-store-artifact.mjs`, `tests/mobile/apple-cloud.mjs`, `tests/mobile/android-signing-source.mjs`, `README.md`, and `.mprlab/ISSUES.md`.
  Prepared output: `scripts/android-signing.mjs`, `scripts/build-store-artifact.mjs`, `source-preparation.json`, `native-preparation.json`, and `ios/LoopAware.xcodeproj/project.pbxproj` under `mobile/prepared/`.

- [x] [B112] (P1) Correct package verification with npm 12
  Goal:
  The package verifier must verify the generated artifact and its installation.

  Evidence:
  `make ci` stops with `package_verify_failed: npm pack returned no package metadata` on npm 12.0.2.
  The verifier reads the output from `npm pack --json` as an array, but npm returns an object.

  Requirements:
  - Verify the generated artifact directly.
  - Reject packages without required files and packages that contain excluded source code.
  - Keep the installation and TypeScript checks.

  Validation:
  Initial `make ci` returned the reported error.
  The log is `/tmp/loopaware-package-initial-ci.log`.
  Before the correction, both new integration tests stopped at the metadata error instead of the required artifact errors.
  The log is `/tmp/loopaware-package-regression-before.log`.
  After the correction, `make client-react-native-check` passed the installation, TypeScript, and two artifact rejection checks.
  Final `make ci` passed, including native validation, backend tests, race tests, and 472 browser and API scenarios.
  The final log is `/tmp/loopaware-package-final-ci-corrected.log`.
  The language review found no errors in this entry. The Governor check found existing differences in six unchanged files.

  Resolution:
  The verifier reads the generated tarball contents directly and installs that artifact for the consumer TypeScript check.
  The package script includes integration tests for a missing README and excluded source code.

  Changed Files:
  `clients/react-native/package.json`, `clients/react-native/scripts/verify-package.mjs`, `clients/react-native/scripts/verify-package.test.mjs`, and `.mprlab/ISSUES.md`.

- [x] [B111] (P1) Use an integer for the Android version code
  Goal:
  Gradle must use the supplied Android version code as an integer.

  Evidence:
  The Android release fails during Gradle configuration with `Value is null`.
  The generated expression calls `toInteger()` on the result of `versionCode(...)`.

  Requirements:
  - Exercise the prepared project through actual Gradle configuration.
  - Change the supplied version code to an integer before assignment.
  - Reject absent or invalid version codes without a default value.
  - Correct the source plugin and regenerate the prepared project.

  Validation:
  The retained `make ci` result applies to source commit `864e72bc99a47c61e226023f0d387cc495910375` before this change.
  Both valid-code cases first failed during actual Gradle configuration with `Value is null`.
  After correction, both supplied versions passed. Gradle rejected absent and nonnumeric version codes.
  Native preparation passed four CocoaPods cases and seven metadata checks.
  The logs are `/tmp/loopaware-b111-initial.log`, `/tmp/loopaware-b111-fixed.log`, and `/tmp/loopaware-b111-preparation.log`.
  Final `make ci` passed, including the Gradle cases, backend and race tests, and 472 browser and API scenarios.
  The final log is `/tmp/loopaware-b111-final-ci.log`.
  The language review found no errors in this entry. The Governor check found existing differences in six unchanged files.

  Resolution:
  The source plugin changes the environment value to an integer before assignment to `versionCode`.
  The prepared project has no default Android version code.
  `make ci` includes the actual Gradle configuration checks.

  Changed Files:
  `Makefile`, `tests/mobile/android-config.mjs`, `mobile/plugins/withStoreBuild.cjs`, and `.mprlab/ISSUES.md`.
  Prepared output: `android/app/build.gradle`, `plugins/withStoreBuild.cjs`, `native-preparation.json`, and `source-preparation.json` under `mobile/prepared/`.

- [x] [B110] (P1) Preserve valid metadata and reject release cleanup errors
  Goal:
  The release phase must reject invalid metadata and preserve custom app values.

  Evidence:
  The generated phase suppresses property-list errors and matches custom values by substring.

  Requirements:
  - Exercise the generated Xcode phase with valid, missing, malformed, and binary property lists.
  - Replace the phase through the repository preparation script.
  - Use Apple Foundation without additional package dependencies.
  - Preserve custom values and remove only the exact development entries.

  Validation:
  Five initial integration cases failed against the original generated phase.
  Fresh preparation passed four CocoaPods cases and seven metadata checks after correction.
  Final `make ci` passed, including 472 browser and API scenarios, backend and race tests, audits, and native bundles.
  The logs are `/tmp/loopaware-b110-preparation-corrected.log` and `/tmp/loopaware-b110-final-ci.log`.
  Existing package versions, dependency lockfiles, and app metadata stayed unchanged at Apple version 1.1.0.

- [x] [B109] (P1) Select native source dependencies explicitly
  Goal:
  Native dependency selection must remain unchanged when a prebuilt service is unavailable.

  Evidence:
  The generated properties select neither React Native nor Expo source dependencies.
  Inherited prebuilt flags can change the selected dependency graph.

  Requirements:
  - Exercise an unavailable prebuilt service through actual CocoaPods.
  - Declare source dependencies and override inherited prebuilt flags through the source plugin.
  - Regenerate native output and verify the deployment install preserves its lock.

  Validation:
  The unavailable-service case first failed during actual CocoaPods evaluation.
  Native preparation passed all four cases after the source plugin correction.
  The deployment install preserved the dependency lock. Existing package versions and app metadata stayed unchanged.
  Generated privacy reasons match the installed Expo FileSystem manifest.
  The preparation log is `/tmp/loopaware-native-review-preparation.log`.
  Final `make ci` passed, including 472 browser and API scenarios.
  The final log is `/tmp/loopaware-native-review-final-ci.log`.

- [x] [B108] (P1) Reject native dependency property errors
  Goal:
  CocoaPods must reject absent or malformed dependency properties.

  Evidence:
  The generated Podfile replaces property read and parse errors with an empty object.

  Requirements:
  - Exercise valid, missing, and malformed properties through actual CocoaPods.
  - Remove the recovery from the source plugin output and regenerate the project.

  Validation:
  Actual CocoaPods first accepted missing and malformed property files.
  All three cases passed after the source plugin correction and native regeneration.
  The focused logs are `/tmp/loopaware-b108-initial.log` and `/tmp/loopaware-b108-fixed.log`.
  Final `make ci` passed, including 472 browser and API scenarios.
  The final log is `/tmp/loopaware-native-review-final-ci.log`.

- [x] [B107] (P1) Remove the missing native test target from the shared scheme
  Goal:
  The shared scheme must reference only targets in the prepared Xcode project.

  Evidence:
  The prepared scheme references LoopAwareTests, but that target is absent from its project.

  Requirements:
  - Verify each scheme target through the prepared project parser.
  - Correct the source plugin and regenerate the retained native project.

  Validation:
  The new scheme check first failed on the absent target.
  It passed after the source plugin correction and native regeneration.
  The focused logs are `/tmp/loopaware-b107-initial.log` and `/tmp/loopaware-b107-fixed.log`.
  Final `make ci` passed, including 472 browser and API scenarios.
  The final log is `/tmp/loopaware-native-review-final-ci.log`.

- [x] [B105] (P1) Save the production environment for Xcode phases
  Goal:
  Use the production Expo config in each Xcode build phase.

  Requirements:
  - Save `NODE_ENV=production` with `NODE_BINARY` in `ios/.xcode.env.local`.
  - Regenerate the prepared cloud hook.
  - Verify the cloud hook and Expo config in separate processes without an inherited `NODE_ENV`.

  Validation:
  The initial regression test failed because Expo could not resolve `expo-dev-client`.
  The corrected hook passed the Expo config export in a separate process.
  Native preparation and focused release checks passed.
  Final `make ci` passed, including 465 browser and API scenarios.

  Resolution:
  The cloud hook saves `NODE_ENV=production` with `NODE_BINARY` for subsequent Xcode phases.

  Changed Files:
  `Makefile`, `mobile/cloud/ci_post_clone.sh`, `tests/mobile/apple-native.mjs`, `README.md`, and the prepared native output.

- [x] [B106] (P1) Align the Apple version with the release decision
  Goal:
  Use the allocated release version in the prepared Apple project.

  Requirements:
  - Keep the committed Apple version and release allocation equal.
  - Verify the prepared Apple version through the release config contract.

  Validation:
  `gix release next semver --format json` selected `v1.1.0` for the current source commit.
  The initial regression test rejected the prepared Apple config without an explicit version.
  `ios.version` and the regenerated `Info.plist` now contain `1.1.0`.
  The version check and focused release checks passed.
  Final `make ci` passed, including 465 browser and API scenarios.

  Resolution:
  The Apple source config declares `1.1.0`, which matches the current release allocation.
  The README gives the required version steps before future Apple releases.

  Changed Files:
  `mobile/app.config.js`, `tests/mobile/apple-native.mjs`, `README.md`, and the prepared native output.

- [x] [B104] (P1) Start CI for every pull request to master.
  Goal:
  Start the required `test` check for all pull requests to `master`.

  Evidence:
  PR #353 changes only license files. CI does not start because of the path filter, but `master` requires the `test` check.

  Requirements:
  - Remove the `pull_request.paths` filter from `.github/workflows/ci.yml`.
  - Make the workflow audit require all pull requests to `master`.

  Validation:
  The initial `make ci` passed with 465 browser and API tests.
  The updated audit rejected the original workflow. After the workflow change, `make security-audit` passed.
  Final `make ci` passed in the primary checkout with 465 browser and API tests.
  The language check found no errors in this entry.
  The Governor check found existing template differences in six unrelated files.

  Resolution:
  Removed the pull request path filter. The workflow audit requires the unrestricted pull request trigger for `master`.

  Changed Files:
  `.github/workflows/ci.yml`, `scripts/audit-github-workflow.py`, and `.mprlab/ISSUES.md`.

- [x] [B103] (P1) Update the mobile YAML parser dependency.
  Goal:
  Pass the mobile dependency audit with the current parser.

  Evidence:
  - The F016 initial CI run failed for `js-yaml` 4.3.1.
  - Advisory `GHSA-2883-xcg3-v3hh` identifies excessive CPU use when parsing repeated empty merge sources.
  - The package maintainer supplies the correction in 4.3.2.

  Requirements:
  - Set the mobile override and lockfile to 4.3.2.
  - Pass `make mobile-check`, `make security-audit`, and final `make ci`.

  Resolution:
  - The override, lockfile, and configuration validator use `js-yaml` 4.3.2.
  - `make mobile-check`, `make security-audit`, and final `make ci` passed on September 8, 2026.


- [!] [B101] (P1) {B102} Keep the site list position after site selection.
  Goal:
  The selected site stays visible when the user selects a site near the end of the list.

  Requirements:
  - Preserve the list position after site selection and automatic save.
  - Keep the selected row and site details consistent.
  - Reveal the selected row after site creation, site deletion, and search changes.
  - Verify the behavior through the real dashboard and API.

  Validation:
  - Run the browser integration test before and after the source change.
  - Run `make ci` after the final source change.
  - Initial `make ci` failed in the mobile dependency audit for `@xmldom/xmldom` advisory `GHSA-6gmq-8vp8-gcm6`.

  Deliverables:
  - The dashboard retains the list position when it replaces the site rows.
  - A browser integration test checks repeated site selection, selected row visibility, site details, and automatic save.
  - Browser tests check selected row visibility after site creation, site deletion, search filtering, and search removal.
  - These transitions reveal the selected row through the renderer.
  - The package script `test:site-actions` selects the applicable browser tests through the integration runner.

  Validation results:
  - Before the source change, the new test failed because `scrollTop` changed from `423` to `0`.
  - Review tests reproduced invisible selected rows after site creation, site deletion, search filtering, and search removal.
  - `LOOPAWARE_TEST_SUITE=test:site-actions make test-integration` passed all 20 tests after the final review correction.
  - `make lint-js` and `git diff --check` passed.
  - Final `make ci` failed at the same mobile dependency audit as the initial run.

  Blocked: B102 prevents the required full CI result. The site list change passed its browser and frontend checks.

  Changed Files:
  `.mprlab/ISSUES.md`, `web/app/index.html`, `tests/specs/dashboard-site-actions.spec.js`, and `tests/package.json`.

- [ ] [B102] (P1) Correct the mobile XML dependency audit failure.
  Goal:
  The mobile dependency set passes the required security audit.

  Requirements:
  - Update the affected mobile XML dependency to a version that passes the current security audit.
  - Keep the current mobile public contract.

  Validation:
  - Initial and final B101 CI runs failed for `@xmldom/xmldom` advisory `GHSA-6gmq-8vp8-gcm6`.
  - The audit reported one moderate vulnerability in the mobile dependency set.
  - Run `make mobile-check` and `make ci` after the dependency correction.

- [x] [B100] (P0) Align the React Native package with release `v1.0.2`.
  Goal:
  The React Native source package must identify the release that the gateway selects.

  Evidence:
  - The gateway selected release `v1.0.2` for the current source commit.
  - The React Native package and lockfile declare version `1.0.1`.
  - Expected result: the package source identifies version `1.0.2`.
  - Actual result: `make release` rejects the npm source identity.

  Requirements:
  - Set the package and lockfile root version to `1.0.2`.
  - Keep the package content and public behavior unchanged.
  - Use the real gateway release boundary as acceptance.

  Validation:
  - Verify the red `make release` result for source version `1.0.1`.
  - Run `make client-react-native-check`.
  - Run `make ci`.
  - Run the release, publication, and deployment operations separately.

  Resolution:
  - The package and lockfile root now identify version `1.0.2`.
  - The package content and public behavior did not change.
  - The red `make release` run rejected source version `1.0.1`.
  - `make client-react-native-check` passed for version `1.0.2`.
  - The final `make ci` run passed all 457 integration scenarios.

  Changed Files:
  `.mprlab/ISSUES.md`, `clients/react-native/package.json`, and
  `clients/react-native/package-lock.json`.

- [x] [B099] (P0) Remove the integration lock after each normal test run.
  Goal:
  The integration runner must remove its topology lock before a sequential test run starts.

  Evidence:
  - Hosted CI completed one fake integration run successfully.
  - The next sequential run stopped because the topology lock still existed.
  - Expected result: normal process cleanup removes the lock deterministically.
  - Actual result: normal process cleanup delegates lock removal to a background guardian.

  Requirements:
  - Make the parent process remove the stack and lock after each normal exit.
  - Keep the cleanup guardian for abrupt parent process loss.
  - Keep concurrent topology rejection unchanged.
  - Verify lock removal after each sequential runner test.

  Validation:
  - Use hosted Go CI run `33044946178` as the red test.
  - Run `make test-integration-runner`.
  - Run `make ci`.

  Resolution:
  - The parent process now removes the stack and lock after normal exit.
  - The cleanup guardian still removes the topology after abrupt parent process loss.
  - The runner test verifies lock removal after each sequential run.
  - `make test-integration-runner` passed.
  - The final `make ci` run passed all 457 integration scenarios.

- [x] [B098] (P0) Align the React Native package with release `v1.0.1`.
  Goal:
  The React Native source package must identify the release that the gateway selects.

  Evidence:
  - The gateway selected release `v1.0.1` for the current source commit.
  - The React Native package and lockfile declared version `1.0.0`.
  - Expected result: the package source identifies version `1.0.1`.
  - Actual result: `make release` rejected the npm source identity.

  Requirements:
  - Set the package and lockfile root version to `1.0.1`.
  - Keep the package content and public behavior unchanged.
  - Use the real gateway release boundary as acceptance.

  Validation:
  - Verify the red `make release` result for source version `1.0.0`.
  - Run `make client-react-native-check`.
  - Run `make ci`.
  - Run the release, publication, and deployment operations separately.

  Resolution:
  - The package and lockfile root now identify version `1.0.1`.
  - The package content and public behavior did not change.
  - The red `make release` run rejected source version `1.0.0`.
  - `make client-react-native-check` passed for version `1.0.1`.
  - The final `make ci` run passed all 457 integration scenarios.

- [x] [B097] (P0) Align the React Native package with the release version.
  Goal:
  The gateway selects `v1.0.0`, but the React Native package declares version `0.8.0`.

  Requirements:
  - Set the package and lockfile root version to `1.0.0`.
  - Keep the package content and public behavior unchanged.
  - Use the real gateway release boundary as acceptance.

  Deliverables:
  - Set the package and lockfile root version to `1.0.0`.
  - Kept the package content and public behavior unchanged.

  Validation:
  - `make release` rejected the `0.8.0` package metadata for the selected `v1.0.0` release.
  - `make client-react-native-check` passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `clients/react-native/package-lock.json`
  - `clients/react-native/package.json`

- [x] [B096] (P0) {B080} Remove the remaining app-owned Pages metadata.
  Goal:
  The gateway release rejects `web/.nojekyll` because the gateway owns each generated Pages metadata file.

  Requirements:
  - Remove the committed `web/.nojekyll` file.
  - Keep the gateway as the sole owner of Pages metadata.
  - Use the real gateway release boundary as acceptance.

  Deliverables:
  - Removed the last reserved gateway metadata file from the Pages source tree.

  Validation:
  - `make release` rejected the committed `web/.nojekyll` file.
  - `make browser-security-audit` passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `web/.nojekyll` (removed)

- [x] [B095] (P0) Keep one owner for the integration test topology.
  Goal:
  The integration runner uses unique project names with one fixed port and subnet. A stale stack prevents the canonical CI boundary.

  Requirements:
  - Give one process exclusive ownership of the integration test topology.
  - Use one canonical Compose project for all integration test runs.
  - Remove the canonical stale stack before a new run starts.
  - Reject a concurrent run before Docker changes the topology.

  Deliverables:
  - Added public runner coverage for concurrent ownership rejection and sequential runs.
  - Set one canonical Compose project for the fixed test topology.
  - Added one cleanup guardian that releases the topology after normal exit or a signal.

  Validation:
  - `make test-integration-runner` passed.
  - `make test-integration-proxy-security` passed with seven scenarios.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `Makefile`
  - `tests/scripts/run-integration.sh`
  - `tests/scripts/test-integration-runner.sh`

- [x] [B093] (P1) Align the container audit with the approved Go image.
  Goal:
  The container audit rejects the approved Go build image after Dependabot updates the image digest.

  Requirements:
  - Require the approved Go image digest in the container audit.
  - Keep Go 1.26.6 and Alpine 3.24 unchanged.
  - Pass the container audit, image build, and repository CI gate.

  Deliverables:
  - Aligned the container audit with the approved image digest.
  - Kept the immutable multi-architecture image contract.

  Validation:
  - `make container-base-audit` passed.
  - `docker build --pull --tag loopaware:pr337 .` passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `scripts/audit-container-bases.sh`

- [x] [B092] (P0) {B088} Set the React Native package version to `0.8.0`.
  Goal:
  The gateway rejects the LoopAware release because the React Native package
  declares version `0.7.53`. The release artifact version is `0.8.0`.

  Requirements:
  - Set the package and lockfile root version to `0.8.0`.
  - Keep the package content and public behavior unchanged.
  - Pass the React Native package check and repository CI gate.

  Deliverables:
  - Set the package and lockfile root version to `0.8.0`.
  - Kept the package content and public behavior unchanged.

  Validation:
  - `make client-react-native-check` passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `clients/react-native/package.json`
  - `clients/react-native/package-lock.json`

- [x] [B094] (P1) Keep the mobile dependency update on the Expo 57 contract.
  Goal:
  Dependabot selects React Native 0.87.0 for Expo 57. The mobile validator also rejects the selected Expo patch set.

  Requirements:
  - Keep Expo 57 with React Native 0.86.2.
  - Use the current Expo 57 patch releases for the accepted Expo packages.
  - Keep the current safe-area package until an update has native acceptance.
  - Require the Expo and React Native version contract in the mobile validator.
  - Pass the mobile validation and repository CI gate.

  Deliverables:
  - Selected one supported Expo 57 dependency set.
  - Rejected the incompatible React Native and safe-area updates.
  - Aligned the mobile validator with the selected dependency set.

  Validation:
  - `npm --prefix mobile ci` passed with zero vulnerabilities.
  - `make mobile-check` passed.
  - The Android and iOS native project preparation checks passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `mobile/package.json`
  - `mobile/package-lock.json`
  - `mobile/scripts/validate-mobile-config.mjs`

- [x] [B091] (P1) Align the mobile dependency validator with the package contract.
  Goal:
  The mobile dependency update changes the supported package versions. The
  mobile config validator rejects these current versions.

  Requirements:
  - Require the current Expo package versions in the mobile config validator.
  - Keep the package metadata and lockfile values aligned.
  - Pass the mobile validation and repository CI gate.

  Deliverables:
  - Updated three exact Expo package checks in the mobile config validator.
  - Kept the package metadata and lockfile values aligned.

  Validation:
  - `make mobile-check` passed.
  - `make ci` passed with 457 integration scenarios.

  Changed Files:
  - `.mprlab/ISSUES.md`
  - `mobile/scripts/validate-mobile-config.mjs`

- [x] [B090] (P0) Use Go 1.26.6 for repository builds.
  Goal:
  GitHub Actions uses Go 1.26.5. The security audit finds five reachable
  standard-library vulnerabilities that Go 1.26.6 corrects.

  Requirements:
  - Require Go 1.26.6 for repository builds and GitHub Actions.
  - Pin the container build stage to the Go 1.26.6 Alpine 3.24 image.
  - Keep the Alpine 3.24 runtime image unchanged.
  - Keep the container base audit aligned with the approved image.

  Deliverables:
  - Updated the Go version contract and the container build image.
  - Updated the container audit and the Docker documentation.

  Validation:
  - `make security-audit` passed with zero reachable vulnerabilities.
  - `make config-audit` passed.
  - `make ci` passed with 456 integration scenarios.

- [x] [B089] (P0) Use the patched mobile Nano ID package.
  Goal:
  The mobile audit rejects `nanoid` version `3.3.17` under advisory
  `GHSA-2v37-7h3g-55p8`. Expo Metro resolves this version through PostCSS.
  The dependency graph now resolves `nanoid` version `3.3.18`.

  Requirements:
  - Resolve the mobile dependency graph to `nanoid` version `3.3.18`.
  - Keep the current Expo and PostCSS contracts.
  - Keep the security audit threshold unchanged.

  Deliverables:
  - Added the Nano ID override to `mobile/package.json`.
  - Updated `mobile/package-lock.json` with the patched package.

  Validation:
  - `make security-audit` passed.
  - `make mobile-check` passed.
  - `make ci` passed with 456 integration scenarios.

- [x] [B088] (P0) {I035,B087} Align the React Native package version with the application release.
  Goal:
  The gateway can prepare the next LoopAware release with the specified React
  Native package. LoopAware source commit
  `6b6bd2ac22b3b5a833c1da562a95ebabd0e06277` has release tag `v0.7.53`.
  The React Native package and its lockfile used version `0.7.52`.
  They now use version `0.7.53`.
  For the successor release, the source package version must be the same as the
  previous application release version. The gateway rejected the npm artifact before publication.

  Requirements:
  - Set the source package and lockfile root version to `0.7.53`.
  - Keep gateway ownership of the staged successor package version.
  - Keep the package files and public behavior unchanged.

  Validation:
  - The React Native package check passed for version `0.7.53`.
  - `make ci` passed with 456 integration scenarios after the B090 merge.
  - The Go security audit found zero reachable vulnerabilities with Go 1.26.6.

- [x] [B087] (P0) Keep the deployment manifest on the canonical schema-v4 contract.
  ### Summary
  The application still declared schema v3, kept release policy in `.mprlab/release.yml`, and declared image visibility after the gateway moved those concerns into one schema-v4 `resources.yml` contract.
  ### Deliverables
  - Embed the SemVer release scheme in `.mprlab/deploy/resources.yml`.
  - Remove image visibility and the obsolete standalone release manifest.
  - Pass the complete canonical CI boundary.
  ### Resolution
  Migrated the manifest to schema v4, embedded `release.scheme: semver`, removed image visibility, and deleted `.mprlab/release.yml`. The complete `make ci` gate passed, including dependency security, Go race coverage, mobile checks, and 456 Playwright/API integration scenarios.
  ### Changed Files
  `.mprlab/deploy/resources.yml`, `.mprlab/release.yml`, `.mprlab/ISSUES.md`.

- [x] [B001] (P1) Stabilize seeded dashboard auth after login redirects.
  ### Summary
  A release run timed out in `dashboard-allowed-origins.spec.js` because `openDashboard()` reached `/login` while waiting for the MPR UI testing auth helper, then waited for dashboard account fields that cannot exist on the landing page.
  ### Deliverables
  - Keep authenticated dashboard helpers on the requested protected page after seeded MPR UI auth succeeds.
  - Preserve the existing MPR UI testing helper contract instead of using private auth globals.
  - Verify the allowed-origins browser coverage and the relevant lint/typecheck gate.
  ### Resolution
  Updated `openAuthenticatedPage()` so seeded MPR UI auth recovers when a protected-page boot redirects to `/login` before the testing helper can authenticate the header. The helper now clears the app logout marker left by that test-only redirect, reopens the original authenticated path, and retries seeded MPR UI auth before dashboard readiness checks run. Validation passed with `make lint-js`, `make test-integration` with 425 Playwright/API integration specs, and final `make ci` with 425 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/helpers/fixtures.js`.
- [x] [B002] (P1) Ignore external-asset route fetches cancelled by test teardown.
  ### Summary
  The Playwright external asset stub can still be handling a same-origin document route when the final browser context closes, causing an otherwise-complete integration run to fail with `route.fetch: Target page, context or browser has been closed`.
  ### Deliverables
  - Treat route errors caused by Playwright page/context/browser teardown as non-actionable cleanup.
  - Continue surfacing real route failures while the page is still active.
  - Verify the formerly failing widget test page coverage and the full CI gate.
  ### Resolution
  Added a narrow teardown classifier around tracked external-asset route handling so Playwright page/context/browser closure during test cleanup no longer fails an otherwise complete run, while non-teardown route errors still propagate. Focused validation passed with `make lint-js` and `env LOOPAWARE_BASE_URL=http://localhost:8090 npm --prefix tests run test -- specs/widget-test-page.spec.js`. Full validation passed with `make ci`, including 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `tests/helpers/externalAssets.js`, `.mprlab/ISSUES.md`.
- [x] [B003] (P1) Keep Timezones labels aligned with geographic markers.
  ### Summary
  The selected-site Timezones map offsets labels far enough from their projected markers that Los Angeles can read as though it belongs around New York, and visit counts compete with the geographic label text instead of living inside the bubbles.
  ### Deliverables
  - Render visit counts inside the Timezones circles.
  - Keep geographic labels centered on their projected marker positions while preserving readable label boxes.
  - Add dashboard coverage for Los Angeles marker placement, bubble-count text, and label alignment.
  ### Resolution
  Updated the Timezones SVG renderer so each bubble renders its visit count centered inside the circle, while the geographic label box stays centered on the projected marker and only moves vertically for collision avoidance. Added dashboard coverage for Los Angeles projected placement, in-circle count text, and label-to-marker x-axis alignment. Validation passed with baseline `make ci`, `make lint-js`, final `make ci`, and a local visual dashboard check using Los Angeles 75 / New York 39 / Unknown 46 seeded traffic.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [B004] (P2) Show native feedback context in the operator mobile app.
  ### Summary
  The operator mobile app checks feedback rows for `source_kind: "mobile"`, but the backend returns native feedback with the canonical `source_kind: "mobile_app"`, causing native feedback rows to appear as Web widget feedback.
  ### Deliverables
  - Align the operator app feedback display condition with the backend mobile feedback source kind.
  - Keep the mobile feedback message type constrained to the backend source-kind contract.
  - Verify the mobile TypeScript gate and full CI pass.
  ### Resolution
  Updated the operator mobile app feedback row detail condition to use the backend `mobile_app` source kind and narrowed `FeedbackMessage.source_kind` to the current backend source-kind union. Validation passed with baseline `make ci`, focused `make mobile-check`, and final `make ci` with 425 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `mobile/App.tsx`, `mobile/src/types.ts`.
- [x] [B005] (P2) Proxy LA Sentry routes in the local gHTTP template.
  ### Summary
  The local gHTTP env template routes `/public/` and `/api/` to the LoopAware API but omits `/sentry/`, so copied local stacks send `/sentry/errors` and `/sentry/browser-errors` to the static server instead of the backend LA Sentry handlers.
  ### Deliverables
  - Add the `/sentry/` proxy route to `configs/.env.ghttp.example`.
  - Keep the route target aligned with the local compose API service name.
  - Verify config audit and the full CI gate pass.
  ### Resolution
  Added `/sentry/=http://loopaware:8080` to the local gHTTP env template so copied local stacks route LA Sentry server and browser ingest requests to the LoopAware API, matching the existing test and computercat proxy templates. Validation passed with `make config-audit` and final `make ci` with 425 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `configs/.env.ghttp.example`.
- [x] [B006] (P0) Replace incorrect four-hour login test with console-clean stale-idle coverage.
  ### Summary
  The existing four-hour login regression asserts an internal prepared-nonce refresh strategy, so it can pass while the user still sees login failure after leaving `/login` open for several hours.
  ### Deliverables
  - Remove the implementation-specific four-hour login tests that inspect refreshed Google Identity nonces.
  - Add black-box browser coverage that loads `/login` with stale auth-restore state, emulates four hours of page idleness, then signs in through the visible header control.
  - Assert the flow produces no console warnings/errors, no hidden auth error events, and no failed auth boundary responses.
  ### Resolution
  Removed the nonce-refresh-specific four-hour login tests and replaced them with one browser scenario that seeds stale TAuth restore state, advances the page clock by four hours, signs in through the header Google control, and asserts the corrected session/nonce contract plus zero console warnings/errors.
  Tightened the Google and TAuth test stubs so `/auth/google` succeeds only when the stub Google credential is bound to the submitted `nonce_token`, matching the stricter shared-auth/TAuth security contract.
  After `mpr-ui@latest` resolved to `3.10.4`, the focused stale-idle regression and canonical auth-state suite passed: the stale restore path uses `/auth/session`, performs no legacy `/me` or `/auth/refresh` anonymous probes, performs no background nonce/GIS initialization work, and initializes GIS once with the click-time nonce.
  The LoopAware Google Identity stub helper now seeds auto-credential behavior before the GIS script is requested so the test can assert zero pre-click initialization without forcing the old background-load contract. The diagnostic treats only navigation-cancelled `/auth/session` checks as non-actionable while still failing on console problems, 4xx auth responses, hidden auth error events, legacy probes, repeated nonces, or missing nonce-bound credential exchange.
  Final validation passed with `make ci` on 2026-06-08, including the stale-idle auth coverage and 393 Playwright/API integration specs.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `tests/helpers/externalAssets.js`, `tests/helpers/tauthStub.js`, `tests/specs/header-auth-state.spec.js`.
- [x] [B007] (P0) Make Google popup auth compatible with edge opener policy.
  ### Summary
  The long-idle login console trace includes a Google Identity popup warning: `Cross-Origin-Opener-Policy policy would block the window.postMessage call`. LoopAware’s tracked proxy hardening headers do not pin a COOP policy, so a live edge that applies strict `same-origin` opener isolation can break or warn on the GIS popup’s opener communication.
  ### Deliverables
  - Set the LoopAware proxy COOP policy to `same-origin-allow-popups` across local, computercat, and test stacks.
  - Add regression coverage proving static and proxied responses carry that popup-compatible policy.
  - Keep the auth failure path visible through the shared auth events rather than relying on browser console noise.
  ### Resolution
  Added `Cross-Origin-Opener-Policy: same-origin-allow-popups` to the local, computercat, and test gHTTP proxy header configuration so GIS popup opener communication is explicitly allowed instead of inheriting a stricter edge default. Updated the security-header regression to assert the COOP value for both static frontend documents and proxied API responses. Tests: `make lint-js`; `LOOPAWARE_TEST_SUITE=test make test-integration` (278 passed); `make ci` (394 integration specs passed).
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `docker-compose.yml`, `docker-compose.computercat.yml`, `tests/docker-compose.yml`, `tests/specs/security-headers.spec.js`.
- [x] [B008] (P0) Cover landing-page login after four idle hours.
  ### Summary
  A user can leave the `/login` landing page open for hours, return, and find that the visible Google sign-in no longer completes login.
  ### Deliverables
  - Add black-box browser coverage that loads `/login`, emulates four hours passing after page load, then attempts the visible header Google sign-in.
  - Keep this change test-only; do not edit production application code.
  - Verify focused header auth coverage and report whether the scenario passes or reproduces the bug.
  ### Resolution
  Added `tests/specs/header-auth-state.spec.js` coverage for a single visible header sign-in attempt after `/login` has stayed loaded for four emulated hours. The test initially reproduced the bug against the previously released shared auth library. The systemic fix shipped in `mpr-ui` `v3.10.3`, jsDelivr `mpr-ui@latest` now resolves to `x-jsd-version: 3.10.3`, and the LoopAware scenario advances the Playwright browser clock so the shared prepared-nonce refresh timers execute before the single sign-in click. Production LoopAware code remains untouched. Tests: `make lint-js`; `make test-integration-all` (394 passed); `make ci` (394 integration tests passed).
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `tests/specs/header-auth-state.spec.js`.
- [x] [B009] (P1) Use `mpr-ui` Google Identity testing helper instead of stub globals.
  ### Summary
  LoopAware auth specs still mutate and inspect the local Google Identity stub global directly, even though this behavior belongs behind `mpr-ui`'s public test-only integration contract.
  ### Deliverables
  - Implement the `google.accounts.id.__mprUiTesting` adapter in the LoopAware GIS route stub.
  - Route all auto-credential, initialized nonce, and initialize-count test access through `MPRUI.testing.googleIdentity`.
  - Verify focused auth coverage and the full `make ci` gate after the supporting `mpr-ui` helper is available from CDN.
  ### Resolution
  Released `mpr-ui` `v3.10.2` with the `MPRUI.testing.googleIdentity` adapter for test-only Google Identity drivers, verified jsDelivr `mpr-ui@latest` resolves to `x-jsd-version: 3.10.2`, and routed LoopAware's GIS route stub plus auth specs through that public helper instead of app-owned stub globals. Focused auth coverage passed with 83 specs, then final `make ci` passed with 393 Playwright/API specs.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `tests/helpers/externalAssets.js`, `tests/specs/header-auth-state.spec.js`, `tests/specs/logout-hardening.spec.js`.
- [x] [B010] (P1) Share Google Identity stub readiness across auth specs.
  ### Summary
  GitHub Actions still fails in `logout-hardening.spec.js` because that spec has a second local `enableAutoGoogleCredentialOnClick` helper that mutates the Google Identity stub before the stub has installed its initialized nonce state.
  ### Deliverables
  - Move the Google Identity initialized-nonce wait into a shared test asset helper.
  - Use the shared wait in both header auth and logout hardening sign-in helpers before mutating stub state.
  - Verify focused logout hardening coverage plus the full `make ci` gate.
  ### Resolution
  Added shared `waitForGoogleIdentityStubInitialized` coverage support in the external asset helper, then reused it from both header auth and logout hardening credential helpers before setting `autoCredentialOnClick`. Focused `logout-hardening` plus `header-auth-state` coverage passed, and final `make ci` passed with 393 Playwright/API specs.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `tests/helpers/externalAssets.js`, `tests/specs/header-auth-state.spec.js`, `tests/specs/logout-hardening.spec.js`.
- [x] [B011] (P1) Stabilize auth browser harness readiness in CI.
  ### Summary
  GitHub Actions intermittently fails while opening authenticated dashboard pages because seeded `mpr-ui` test authentication can evaluate during a transient navigation, and the long-idle Google nonce regression can mutate the Google Identity stub before the stub state has been installed.
  ### Deliverables
  - Retry seeded `mpr-ui` browser-session authentication only across transient navigation/context swaps.
  - Wait for the Google Identity stub and initialized nonce config before long-idle login tests mutate or read stub state.
  - Verify focused dashboard allowed-origin and header-auth coverage plus the full `make ci` gate.
  ### Resolution
  Made the seeded `mpr-ui` browser authentication helper retry only transient Playwright navigation/context-loss errors between readiness and `page.evaluate`, and made header auth tests wait for the Google Identity stub's initialized nonce config before toggling auto credential behavior or reading nonce state. Focused coverage for `dashboard-allowed-origins` and `header-auth-state` passed, then final `make ci` passed with 393 Playwright/API specs.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `tests/helpers/fixtures.js`, `tests/specs/header-auth-state.spec.js`.
- [x] [B012] (P1) Restore feedback bubble color customization.
  ### Summary
  Operators can still adjust feedback bubble placement and feedback input visibility, but the dashboard and widget test page no longer expose a way to customize the feedback bubble color.
  ### Deliverables
  - Add a persisted widget accent color setting with edge validation.
  - Expose the color control in the dashboard Feedback widget card and widget test page.
  - Return the saved accent through public widget configuration and apply it to the rendered bubble.
  - Add black-box API, dashboard, and widget coverage.
  ### Resolution
  Added `widget_accent_color` as a persisted site setting with lowercase `#rrggbb` edge validation, migration backfill, admin/public API exposure, dashboard autosave support, widget-test page editing and preview, and runtime widget application to the feedback bubble and Send button. Added API, dashboard, widget runtime, and widget-test page coverage. Baseline and final `make ci` passed.
  ### Changed Files
  `.mprlab/ISSUES.md`, `README.md`, `internal/api/admin.go`, `internal/api/public.go`, `internal/api/public_additional_test.go`, `internal/api/public_test.go`, `internal/model/models.go`, `internal/storage/database.go`, `internal/storage/database_test.go`, `internal/storage/migrations.go`, `tests/specs/api-admin.spec.js`, `tests/specs/api-public.spec.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-site-actions.spec.js`, `tests/specs/widget-integration.spec.js`, `tests/specs/widget-test-page.spec.js`, `web/app/index.html`, `web/app/widget-test/index.html`, `web/widget.js`.
- [x] [B013] (P0) Recover login after long-idle Google nonce expiry.
  ### Summary
  Leaving a public LoopAware page open long enough for the prepared Google/TAuth nonce to expire can make the next header sign-in popup complete visually while the credential exchange stays unauthenticated.
  ### Deliverables
  - Reproduce the long-idle login path through black-box browser coverage.
  - Fix the shared CDN-hosted `mpr-ui` auth controller so expired GIS callback nonces cannot reach `/auth/google`.
  - Verify LoopAware recovers by preparing a fresh nonce and completing the next sign-in.
  ### Resolution
  Published `mpr-ui` `v3.10.1`, which timestamps prepared GIS nonces, rejects expired callback nonces before TAuth credential exchange, emits `mpr-ui.auth.stale_nonce`, and primes a fresh nonce for the next sign-in attempt. Added LoopAware Playwright coverage that advances the page clock past nonce freshness, verifies the stale click does not call `/auth/google`, then verifies the next click exchanges the refreshed nonce and reaches `/app`. Verified jsDelivr `mpr-ui@latest` resolves to `x-jsd-version: 3.10.1`, then ran `make test-integration-all` and `make ci`.
  ### Changed Files
  `tests/specs/header-auth-state.spec.js`, `.mprlab/ISSUES.md`.
- [x] [B014] (P0) Restore GitHub Actions browser setup before CI timeout.
  ### Summary
  The GitHub Actions `test` job cancels before `make ci` starts because `npm --prefix tests run install:browsers` spends the 15-minute job budget installing every Playwright browser and Linux dependency even though the suite runs Chromium-only.
  ### Deliverables
  - Install only Chromium for Playwright browser coverage.
  - Keep CI dependency installation locked to the tracked package lockfile.
  - Preserve the local `make ci` gate and verify the full suite still passes.
  ### Resolution
  Changed GitHub Actions to install test dependencies with `npm ci`, run Playwright against the runner's system Chrome instead of downloading bundled Chromium, disable Playwright video capture when a system browser channel is selected so cached Playwright ffmpeg is not required, increased the job timeout to 30 minutes, and kept the integration-script fallback aligned with the configured browser channel. Verified `npm --prefix tests ci`, the system-Chrome Playwright configuration, and full local `make ci` with 383 Playwright/API tests passing.
  ### Changed Files
  `.github/workflows/ci.yml`, `tests/playwright.config.js`, `tests/package.json`, `tests/scripts/run-integration.sh`, `.mprlab/ISSUES.md`.
- [x] [B015] (P0) Verify successful login lands on a loaded dashboard.
  ### Summary
  Add black-box browser coverage for the full login completion path: an unauthenticated user starts from `/login`, completes Google/TAuth sign-in, receives a usable session, reaches `/app`, and sees the authenticated dashboard loaded.
  ### Deliverables
  - Add Playwright integration coverage that drives the login page sign-in flow rather than pre-seeding a session before navigation.
  - Assert the final dashboard URL and visible authenticated dashboard state.
  - Fix any auth handoff regression exposed by the new coverage.
  ### Resolution
  Added black-box Playwright coverage for the login CTA completing TAuth exchange, receiving a session cookie, reaching `/app`, waiting for the loaded dashboard, and verifying authenticated header/user state. The TAuth test stub now writes the post-exchange session cookie so the browser test matches the real login handoff. `make ci` passed.
- [x] [B016] (P0) Make IP rate limits independent of wall-clock bucket boundaries.
  ### Summary
  `make ci` exposed an intermittent LA Sentry browser rate-limit failure where requests started near the end of a 30-second wall-clock bucket could split across buckets and avoid the intended per-window limit.
  ### Deliverables
  - Use per-client rate windows that start at the first request in the window.
  - Apply the same boundary-safe behavior to public and browser Sentry rate limits.
  - Verify the black-box integration suite no longer lets the boundary case through.
  ### Resolution
  Replaced wall-clock bucket counters with per-client windows for public API and LA Sentry browser rate limits, updated helper tests, and verified `make test-integration-api` plus `make ci` pass.
- [x] [B017] (P1) Fix subscription confirmation brand navigation.
  ### Summary
  The LoopAware brand link on subscription token pages points to `#top`, so confirming a subscription leaves the user trapped on the confirmation page through the natural header flow.
  ### Deliverables
  - Make subscription token page brand links navigate to LoopAware instead of scrolling the current page.
  - Route unauthenticated users to `/login` and authenticated users to `/app`.
  - Add black-box browser coverage for the public-page brand navigation behavior.
  ### Resolution
  Replaced subscription token page brand `#top` links with auth-aware LoopAware home links, reused shared header auth state to update public-page brand destinations to `/login` or `/app`, added Playwright coverage for signed-out and signed-in public-page brand navigation, and verified `make ci` passes.
- [x] [B018] (P0) Make production landing login use a real Google sign-in control.
  ### Summary
  The production `/login` dashboard CTAs intercept clicks and programmatically re-click the header Google sign-in target. Real Google sign-in is rendered inside a cross-origin iframe, so this delegated click path can lose the user's direct activation and leave the user on the landing page instead of opening the sign-in flow.
  ### Deliverables
  - Replace landing dashboard CTA triggers with first-class `mpr-login-button` controls.
  - Remove the delegated dashboard-login click bridge that programmatically clicks the header Google sign-in target.
  - Add black-box browser coverage that signs in from the landing-page control and reaches the loaded dashboard.
  ### Resolution
  Replaced the landing dashboard CTA anchors with real `mpr-login-button` controls, removed the programmatic dashboard-login click bridge from `web/header-auth.js`, scoped runtime auth bootstrap so the login-page header no longer creates a competing Google controller, updated the Google test stub to expose a clickable rendered sign-in button, added black-box landing-login coverage through the loaded dashboard, and verified `make ci` passes.
- [x] [B019] (P0) Use config-first mpr-ui/TAuth authentication.
  ### Summary
  LoopAware still bootstraps authentication with app-owned `tauth.js` loading, direct TAuth helper globals, manual `tauth-*` attributes, and multiple login controls on `/login`. This interferes with mpr-ui's shared auth lifecycle and can trigger duplicate `/me`/`/auth/refresh` probes plus repeated Google Identity initialization.
  ### Deliverables
  - Serve `/config-ui.yaml` and let `mpr-ui-config.js` apply auth attributes before loading the mpr-ui bundle.
  - Remove direct `tauth.js` loading and app-owned Google/TAuth helper orchestration.
  - Keep LoopAware code limited to public auth events, redirects, and product-specific overlays.
  - Add black-box browser coverage that the login page has a single Google auth controller.
  ### Resolution
  Moved LoopAware auth configuration to `/config-ui.yaml`, switched served pages to the `mpr-ui-config.js` and bundle-marker flow using `mpr-ui@latest`, removed direct `tauth.js`/TAuth helper globals, and kept app code to public mpr-ui auth events plus product redirects/overlays. Fixed the shared `mpr-ui` nonce lifecycle bug that mismatched GIS nonce tokens after unauthenticated `/me`/`/auth/refresh` bootstrap, published the fix upstream, updated black-box coverage for the single auth controller, TAuth credential exchange, and logout failure recovery, and verified `make ci` passes.
- [x] [B020] (P0) Keep the login page Google sign-in in the header actions.
  ### Summary
  The `/login` page needs the visible Google sign-in control in the right side of the header without making LoopAware own Google/TAuth bootstrap or creating a second mpr-ui auth controller.
  ### Deliverables
  - Render the login page Google sign-in as a shared `mpr-ui` control inside the header action area.
  - Keep `/login` on the config-first `mpr-ui@latest` path with no app-owned TAuth bootstrap.
  - Preserve single-controller coverage for `/me`, `/auth/refresh`, and Google Identity initialization.
  ### Resolution
  Kept `/login` on the canonical `<mpr-header data-config-url="/config-ui.yaml">` path so the built-in header Google button remains in the right-side header actions. Fixed and published `mpr-ui` so nested header user menus mirror header auth events/state instead of starting their own profile bootstrap, preserving a single mpr-ui auth owner for `/me`, `/auth/refresh`, and Google Identity initialization. Updated Playwright coverage for header-right placement, TAuth config ownership, credential exchange, and the single auth controller.
- [x] [B021] (P0) Remove LoopAware-owned Google auth scaffolding.
  ### Summary
  LoopAware must not load or inspect Google authentication plumbing directly. Browser authentication scaffolding belongs to `mpr-ui`; session verification belongs to TAuth's verifier. LoopAware should only consume public `mpr-ui` auth lifecycle events and perform product-specific redirects, overlays, and authorization.
  ### Deliverables
  - Remove explicit Google Identity Services script loading from LoopAware-authored HTML pages.
  - Remove LoopAware JavaScript selectors that target the shared header's Google sign-in internals.
  - Keep login redirects driven by documented `mpr-ui` auth lifecycle events.
  - Add black-box coverage proving served LoopAware HTML does not include direct GIS script tags while the shared sign-in flow still works.
  ### Resolution
  Removed direct Google Identity Services script tags from LoopAware-authored auth pages and dashboard preview pages. Replaced the LoopAware header auth click probe against shared Google-control internals with documented `mpr-ui:auth:status-change` and `mpr-ui:header:signin-click` lifecycle handling. Updated README, architecture, PRD, marketing copy, privacy, and terms language so LoopAware describes the auth boundary as shared `mpr-ui`/TAuth sign-in plus TAuth verifier-backed session validation. Added black-box Playwright coverage that fetches each auth page over HTTP and verifies the served HTML does not load GIS directly while the shared sign-in flow still passes. Follow-up coverage now forces delayed authenticated mpr-ui reconciliation after explicit logout so the protected dashboard keeps the logout overlay active until redirect. `make ci` passed.
  ### Changed Files
  `ARCHITECTURE.md`, `PRD.md`, `README.md`, `docs/loopaware-marketing-blurb.md`, `tests/specs/header-auth-state.spec.js`, `tests/specs/logout-hardening.spec.js`, `web/header-auth.js`, shared auth HTML pages under `web/`.
- [x] [B022] (P0) Gate timeout logout redirect on successful response.
  ### Summary
  The session-timeout logout flow redirects to `/login` after any resolved `/auth/logout` fetch response. HTTP 4xx/5xx responses still resolve, so a failed server logout can move users off `/app` while their server session remains valid.
  ### Deliverables
  - Redirect to the landing page only after `/auth/logout` returns a successful response.
  - Keep failed timeout logout attempts on the authenticated dashboard with visible, recoverable UI state.
  - Add black-box browser coverage for the failed logout response path.
  ### Resolution
  Updated the dashboard timeout logout request to throw on non-OK `/auth/logout` responses, recover the dashboard overlay state on failure, and restart the idle manager when the session-timeout flow remains on `/app`. Added black-box browser coverage for a failed session-timeout logout response and verified the full `make ci` gate passes.
- [x] [B023] (P0) Restore dashboard allowed-origin browser coverage stability.
  ### Summary
  Full `make ci` times out in the dashboard allowed-origin browser tests before the suite can complete. The failure appears before the B008 changed path and was reproduced in both the pre-change baseline and post-change CI attempt.
  ### Deliverables
  - Reproduce the `specs/dashboard-allowed-origins.spec.js:88` timeout in isolation.
  - Identify whether the failure belongs to dashboard auth settling, the allowed-origin UI flow, or the Playwright harness setup.
  - Restore the full `make ci` gate.
  ### Resolution
  Moved seeded browser-auth synchronization to the public `MPRUI.testing` helper exposed by the shared header package and released that helper through CDN-hosted mpr-ui. Updated the harness to match the current mpr-ui no-anonymous-probe contract. While restoring the full gate, fixed a follow-on dashboard autosave race so disabling both widget feedback controls shows the validation error immediately and stale autosave success responses no longer hide the invalid state. `make ci` passed.
- [x] [B024] (P0) Enforce CDN-only shared UI assets.
  ### Summary
  LoopAware must never carry a local `tools/mpr-ui` checkout or test-time vendored shared UI bundle; all third-party and shared UI assets must come from CDN-hosted URLs.
  ### Deliverables
  - Remove the local `tools/mpr-ui` symlink from the workspace.
  - Remove local/shared-asset fallback and test-time CDN patching from the Playwright asset harness.
  - Add a CI guard that fails when `tools/mpr-ui` exists.
  - Verify the failing dashboard/auth browser cases pass against CDN-hosted `mpr-ui@latest`.
  ### Resolution
  Removed the `tools/mpr-ui` symlink, removed local mpr-ui reads and test-time asset patching from `tests/helpers/externalAssets.js`, and added a config-audit rule with coverage that rejects `tools/mpr-ui`. Published `mpr-ui` tag `v3.9.7` so `mpr-ui@latest` exposes `MPRUI.testing`, then verified the 27 dashboard/auth cases from the failed run pass against CDN-only assets.
- [!] [B025] (P0) Restore production dashboard access after TAuth login.
  ### Summary
  The production dashboard can remain unauthenticated after the shared TAuth login handoff when the LoopAware API runtime drifts from the TAuth tenant cookie-name/signing-key contract or when the first dashboard API request observes a transient stale auth state before a full page refresh.
  ### Deliverables
  - Verify the live production login/dashboard path and identify the failing layer.
  - Align the deployed LoopAware API session cookie name with the TAuth `loopaware` tenant.
  - Add gateway-side validation so future deploy config cannot mismatch the two values.
  - Verify the local LoopAware suite and focused gateway config checks pass.
  ### Progress
  Identified the live production cookie contract on 2026-05-27: TAuth's `loopaware` tenant clears `app_session_loopaware` and `app_refresh_loopaware` with `Domain=mprlab.com`, `SameSite=None`, and `Secure`, while LoopAware static production config still points dashboard API traffic at `https://loopaware-api.mprlab.com` and TAuth traffic at `https://tauth-api.mprlab.com`.
  Added LoopAware-side auth recovery so a post-login dashboard API 401 calls TAuth `/auth/refresh` with the configured tenant and retries the API request once before redirecting to `/login`. Added black-box Playwright coverage for the stale-first-`/api/me` path that previously required a manual full page refresh. Extended `cmd/configaudit` so LoopAware `TAUTH_TENANT_ID`, `TAUTH_JWT_SIGNING_KEY`, and `TAUTH_SESSION_COOKIE_NAME` must match the matching TAuth tenant env values, and aligned the example env placeholders that the new audit exposed as drift. `make ci` passed.
  Follow-up 2026-06-02: isolated the long-idle login button symptom to an expired GIS nonce callback in shared `mpr-ui` and resolved it in B019 by publishing `mpr-ui` `v3.10.1`; B011 remains blocked on the separate production runtime-config deploy/verification item below.
  Follow-up 2026-07-02: B032 removed the exact configaudit value-matching rule. LoopAware configaudit now validates the runtime config schema, required keys, placeholder coverage, and required non-empty values, while concrete TAuth and Pinguin secret/cookie values remain operator-owned deployment inputs.
  Blocked: applying and verifying the corrected production runtime config still requires the `mprlab-gateway` deploy step that previously stopped at the interactive `Gateway sudo password:` prompt.
  ### Changed Files
  `cmd/configaudit/main.go`, `cmd/configaudit/main_test.go`, `configs/.env.loopaware.example`, `configs/.env.loopaware.computercat.example`, `tests/specs/header-auth-state.spec.js`, `web/app/index.html`, `.mprlab/ISSUES.md`.
- [x] [B026] (P0) Restore integration Pinguin startup after config schema drift.
  ### Summary
  Baseline `make ci` no longer reaches the API and browser integration suites because the Pinguin service in `tests/docker-compose.yml` rejects LoopAware's bundled Pinguin config. The runtime now treats TAuth identity metadata as a shared-shell concern and fails on the stale `tenants[].identity` shape.
  ### Deliverables
  - Update the LoopAware-owned Pinguin config fixture to match the current Pinguin runtime schema.
  - Keep TAuth provider metadata in the TAuth/shared-shell config path, not inside Pinguin tenant config.
  - Preserve email notification test wiring for the LoopAware tenant.
  - Verify the API integration slice starts successfully before proceeding with reporting work.
  ### Resolution
  Removed stale Pinguin tenant identity metadata from the LoopAware Pinguin config, added the current disabled SMTP submission/forwarding section defaults to the tracked test and example envs, and removed the obsolete config-audit Google-provider invariant. Verified the API integration slice passes with 108 tests and the full `make ci` gate passes with 358 integration tests.
- [x] [B027] (P0) Scope scheduled report device and timezone totals to the report window.
  ### Summary
  Weekly traffic report emails can show a seven-day page-view total while Devices and Timezones list larger all-time visit totals, making the report internally inconsistent.
  ### Deliverables
  - Use the same report-window filter for scheduled email Devices and Timezones as the headline counts and Top pages.
  - Keep dashboard all-time device/timezone breakdown endpoints unchanged.
  - Add regression coverage proving old visits do not inflate the weekly email breakdown sections.
  ### Resolution
  Added window-scoped device and timezone statistics methods that share the VisitTrend UTC day window. Scheduled traffic report emails now use those windowed breakdowns while dashboard device/timezone endpoints keep their existing all-time behavior. Added regression coverage proving old visits do not appear in weekly email Devices, Timezones, Top pages, or headline totals. `make ci` passed.
  ### Changed Files
  `internal/api/site_stats.go`, `internal/api/traffic_report_schedule.go`, `internal/api/traffic_report_schedule_test.go`, `internal/api/admin_helpers_test.go`, `internal/api/admin_test.go`, `.mprlab/ISSUES.md`.
- [x] [B028] (P1) Fix global traffic report review findings.
  ### Summary
  Review found that the global traffic report page can hide report-definition load failures, schedule edits can overwrite saved timezones with the browser timezone, and the locked default report name appears like a broken editable field.
  ### Deliverables
  - Preserve report-definition load errors without loading downstream report data that clears the visible failure.
  - Preserve saved selected-site and all-sites schedule timezones when editing other schedule fields.
  - Render the built-in all-sites report name as an explicit read-only default state while keeping custom reports nameable.
  - Add black-box dashboard coverage for the corrected behaviors.
  ### Resolution
  Report-definition load failures now stop the all-sites reporting load chain so downstream stats cannot clear the visible error. Traffic report schedule responses expose whether they are persisted, letting the dashboard seed unsaved defaults from the browser timezone while preserving saved selected-site and all-sites timezones on later edits. The built-in all-sites report now renders as an explicit read-only default report while custom reports keep the editable name input. Added black-box API and dashboard coverage for these paths. `make ci` passed.
  ### Changed Files
  `internal/api/portfolio_traffic_report.go`, `internal/api/traffic_report_schedule.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`, `.mprlab/ISSUES.md`.
- [x] [B029] (P1) Remove aggregate top-pages sections from all-sites traffic reports.
  ### Summary
  All-sites traffic reports rank bare URL paths across unrelated properties, which makes the Top pages section noisy and misleading for aggregate reports even though it remains useful for individual-site reports.
  ### Deliverables
  - Remove top-pages data and sections from all-sites report API/dashboard/email output.
  - Keep individual-site traffic report Top pages unchanged.
  - Add regression coverage proving all-sites reports summarize sites without aggregate top-pages output.
  ### Resolution
  Removed aggregate Top pages output from portfolio traffic report API responses, dashboard rendering, and scheduled email templates while keeping selected-site Top pages unchanged. Added API, dashboard, element, and email-template regression coverage proving all-sites reports omit aggregate top-pages output. `make ci` passed.
  ### Changed Files
  `internal/api/portfolio_traffic_report.go`, `internal/api/templates/portfolio_traffic_report_email.txt`, `internal/api/portfolio_traffic_report_test.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`, `.mprlab/ISSUES.md`.
- [x] [B030] (P1) Keep dashboard SSE streams alive through gateway read timeouts.
  ### Summary
  Production dashboard SSE streams for favicon and feedback updates can sit idle longer than the gateway upstream read timeout, causing Chrome to report `ERR_HTTP2_PROTOCOL_ERROR` when the proxy closes the stream.
  ### Deliverables
  - Emit backend SSE comment heartbeats more frequently than the gateway 80s read timeout.
  - Cover favicon, feedback, and subscription test SSE streams with handler tests that prove heartbeat frames are written.
  - Verify backend stream coverage without relying on slow production-duration timers.
  ### Resolution
  Added 30s `: heartbeat` comment frames to the favicon, feedback, and subscription test SSE loops, with focused handler coverage using shortened test intervals. `go test ./internal/api` and `go test ./...` pass.
  The I012 chart-scale assertion blocker was removed by targeting the rendered SVG text labels directly; focused `dashboard-traffic.spec.js` coverage passed. Full `make ci` now passes with 383 Playwright/API tests.
  ### Changed Files
  `internal/api/admin.go`, `internal/api/site_subscribe_test_handlers.go`, `internal/api/stream_handlers_test.go`, `.mprlab/ISSUES.md`.
- [x] [B031] (P1) Ignore disposed external-asset responses during browser teardown.
  ### Summary
  Baseline `make ci` failed in the widget test page browser coverage after the spec completed because the external-asset route handler attempted to read a same-origin document response that Playwright had already disposed during page/context teardown.
  ### Deliverables
  - Treat disposed route responses caused by Playwright teardown as non-actionable cleanup.
  - Continue surfacing real external-asset route failures while the page remains active.
  - Verify the formerly failing widget test page coverage and the full CI gate.
  ### Resolution
  Extended the external asset route teardown classifier to include Playwright's disposed response error after baseline `make ci` failed in the completed widget test page cleanup path. Final validation passed with `make ci`, including 430 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/helpers/externalAssets.js`.
- [x] [B032] (P0) Remove exact cross-service value checks from configaudit.
  ### Summary
  `make deploy` failed during its local `make ci` preflight because `cmd/configaudit` still enforced `loopaware.auth.tauth.jwt_signing_key must match tauth.TAUTH_TENANT_JWT_SIGNING_KEY_LOOPAWARE`, even though deployment config validation should verify schemas and required values without hardcoding the exact operator-owned TAuth/Pinguin values.
  ### Deliverables
  - Remove configaudit equality checks for LoopAware/TAuth JWT signing key, session cookie name, tenant ID, Pinguin auth token, and Pinguin/TAuth signing key values.
  - Keep placeholder coverage, runtime YAML loading, schema checks, and required non-empty value validation.
  - Add coverage proving cross-service operator value drift is accepted by configaudit.
  - Verify the deploy-blocking configaudit command and the full LoopAware gate.
  ### Resolution
  Removed the cross-service invariant comparison pass from `cmd/configaudit`; the audit still renders and validates `configs/config.loopaware.yml` through `serverconfig.LoadWithLookup`, so missing placeholders and empty required runtime fields remain failures. Added configaudit coverage that intentionally gives LoopAware, TAuth, and Pinguin different concrete signing key, session cookie, and token values while expecting the audit to pass. Validation passed with focused configaudit tests, `go run ./cmd/configaudit`, and final `make ci`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `CHANGELOG.md`, `cmd/configaudit/main.go`, `cmd/configaudit/main_test.go`, `cmd/configaudit/main_additional_test.go`.
- [x] [B033] (P0) Align the deploy entrypoint with `.mprlab/deploy` artifacts.
  ### Summary
  The deploy metadata migration moved app-owned deployment resource artifacts under `.mprlab/deploy/`, but `make deploy`, `scripts/deploy.sh`, and README still defaulted to `deploy/app.yml`. That made the deployment entrypoint incompatible with the current governance path and left the old `deploy/ansible/resources.yml` location in the tracked tree.
  ### Deliverables
  - Move the app deploy manifest to `.mprlab/deploy/app.yml`.
  - Keep the resource manifest under `.mprlab/deploy/resources.yml`.
  - Update the Makefile, deploy wrapper, README, and changelog to describe the current deployment artifact path.
  - Verify a non-deploying `make deploy` invocation resolves the `.mprlab/deploy/app.yml` manifest.
  ### Resolution
  Moved `deploy/app.yml` to `.mprlab/deploy/app.yml`, kept the app-owned resource manifest under `.mprlab/deploy/resources.yml`, and updated the default `APP_MANIFEST`, deploy script help/defaults, and README deploy docs to point at `.mprlab/deploy/app.yml`. Validation passed with `bash -n scripts/deploy.sh`, a non-deploying `make deploy DEPLOY_ARGS="--skip-ci --skip-image-verify --skip-backend --skip-pages"`, `make config-audit`, `git diff --check`, and final `make ci`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `.mprlab/deploy/app.yml`, `.mprlab/deploy/resources.yml`, `CHANGELOG.md`, `Makefile`, `README.md`, `scripts/deploy.sh`, `deploy/app.yml`, `deploy/ansible/resources.yml`.
- [x] [B034] (P1) Show trailing 24-hour traffic for the 1-day interval.
  ### Summary
  The dashboard 1-day traffic interval can show no trend, source, and engagement data even when visits occurred within the last 24 hours, because the interval is sourced from a day-bucket query instead of a rolling 24-hour window.
  ### Deliverables
  - Treat `interval=1day` as the past 24 hours across selected-site traffic endpoints and CSV export.
  - Preserve the 30-day and all-time interval semantics.
  - Add black-box API coverage proving visits inside the trailing 24-hour window appear and older visits do not.
  ### Resolution
  Replaced the selected-site and all-sites `1day` traffic window with a trailing 24-hour cutoff while preserving UTC day-bucket behavior for longer intervals and all-time reporting. Added API coverage for 23-hour versus 25-hour visits across dashboard stats, top pages, attribution, and trend output. Review follow-up removed the generated Playwright console log from the branch and changed scheduled traffic report email totals to read aggregate page-view and unique-visitor counts, with coverage for split daily trend buckets. Validation passed with focused `go test`, full `go test ./internal/api`, `git diff --check`, and final `make ci`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `.playwright-cli/console-2026-07-03T21-41-36-761Z.log`, `internal/api/admin.go`, `internal/api/admin_test.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/site_stats.go`, `internal/api/site_stats_additional_test.go`, `internal/api/traffic_report_schedule.go`, `internal/api/traffic_report_schedule_test.go`.
- [x] [B035] (P0) Recover release publishing when the current tag image is missing.
  ### Summary
  Running `make release && make publish` from a clean `master` already tagged as `v0.7.39` stops in release after the full CI gate because there are no changelog notes for `v0.7.40`, while `make deploy` later fails because `ghcr.io/tyemirov/loopaware:v0.7.39` is missing. The release cycle should make the existing-tag publish repair path explicit and fail deploy before expensive CI when the required image is absent.
  ### Deliverables
  - Make `make release` a successful no-op when `HEAD` is already covered by the current release tag, so chained `make release && make publish` can repair the image for that existing tag.
  - Make deploy image verification report a stable `make publish` recovery message when the release image is not published.
  - Verify deploy image presence before rerunning deployment CI.
  - Add a CI guard for the release/publish/deploy workflow contract and update the README runbook.
  ### Resolution
  Made `make release` exit successfully before CI when `HEAD` is already covered by the current release tag, so `make release && make publish` can repair Docker images for that existing tag instead of attempting an empty release. Moved deploy image verification before the deployment CI gate and wrapped missing registry image inspection failures with an explicit `make publish` recovery message. Added `release-workflow-check` to the Makefile lint path to guard release idempotency, deploy image verification ordering, and README recovery documentation. Validation passed with baseline `make ci`, `bash -n scripts/release.sh scripts/publish.sh scripts/deploy.sh`, `make release-workflow-check`, a missing-image deploy probe using `make deploy DEPLOY_ARGS="--skip-ci --image ghcr.io/tyemirov/loopaware-nonexistent-b035"`, `git diff --check`, `make lint-js`, and final `make ci`.

  Current contract note: Superseded by B039 and B042. Release always prepares a new canonical artifact set; publication repair and provider mutation belong to the separate publish phase.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `scripts/deploy.sh`, `scripts/release.sh`, `scripts/validate-release-workflow.mjs`.
- [x] [B036] (P0) Fail iOS store submit before archive when App Store Connect app id is missing.
  ### Summary
  `make release` can spend the full iOS archive/export path and only then fail in `submit-ios` with `iOS upload requires MOBILE_IOS_ASC_APP_ID or LOOPAWARE_MOBILE_IOS_ASC_APP_ID`, because the upload identity is validated after `build-ios` completes.
  ### Deliverables
  - Validate App Store Connect upload identity and credentials before `make submit-ios` builds the IPA.
  - Validate the same iOS upload inputs before `make release` creates a repository release when iOS upload is enabled.
  - Keep `make build-ios` usable as a build-only artifact command.
  - Add a mobile config guard for the pre-archive submit preflight.
  - Update the mobile publishing runbook and verify the missing-id path fails before archive work.
  ### Resolution
  Added `submit-ios-preflight` to validate App Store Connect upload identity and credentials without requiring a built IPA, changed `submit-ios` to run that preflight before invoking `build-ios`, and made `make release` run the same iOS preflight before `make ci` and release creation when iOS upload is enabled. Kept `make build-ios` as a build-only artifact path. Updated mobile config validation and README release/mobile publishing docs to lock in the pre-archive and pre-release upload-input checks. Validation passed with baseline `make ci`, `bash -n scripts/release.sh scripts/publish.sh scripts/deploy.sh`, `node --check mobile/scripts/submit-ios.mjs`, `npm --prefix mobile run validate-config`, missing-id `make submit-ios` preflight proof that did not reach `build-ios`, positive `submit-ios.mjs --preflight-only` proof with a dummy numeric ASC app id, a fake-helper `scripts/release.sh` proof that stopped at `submit-ios-preflight` before `make ci`, `git diff --check`, `make lint-js`, and final `make ci`.

  Current contract note: Superseded by B039 and B042. Release builds the exact IPA; App Store Connect validation and upload authority are publication-phase checks.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `scripts/release.sh`, `mobile/scripts/submit-ios.mjs`, `mobile/scripts/validate-mobile-config.mjs`.
- [x] [B037] (P0) Load the repository env before release mobile store preflight.
  ### Summary
  After B036 moved iOS upload validation before archive work, `make release` still failed with a missing App Store Connect app id because the release path did not load the local `configs/.env.loopaware` file before running the mobile store preflight.
  ### Deliverables
  - Load the canonical local LoopAware env file before mobile store preflight and submit work in `make release`.
  - Keep the already-tagged release no-op path ahead of store env requirements so `make release && make publish` still repairs existing release images.
  - Export the loaded env to recursive `make submit-ios` and `make submit-android` invocations.
  - Add guards and docs for the release env contract.
  ### Resolution
  Added `RELEASE_ENV_FILE` with the canonical default `configs/.env.loopaware`, changed `make release` to pass that env file to `scripts/release.sh`, and made the release script parse and export the dotenv entries before native mobile store preflight and submit work. The env load remains after the existing already-tagged no-op check, so `make release && make publish` can still repair existing release images without requiring store upload inputs. Added the LoopAware App Store Connect app id to the tracked LoopAware env templates, merged the config-directory README guidance into the root README, removed `configs/README.md`, and guarded the release env contract in both release workflow and mobile config validation. Also added the non-secret app id to the ignored local `configs/.env.loopaware` on this machine. Validation passed with baseline `make ci`, `bash -n scripts/release.sh scripts/publish.sh scripts/deploy.sh`, `make release-workflow-check`, `npm --prefix mobile run validate-config`, `git diff --check`, release env harness proofs for local and temporary `RELEASE_ENV_FILE` loading before iOS preflight, `make lint-js`, and final `make ci`.

  Current contract note: Superseded by B039 and B042. The env file still supplies build/publication credentials, but store authority and upload no longer run inside release.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `CHANGELOG.md`, `Makefile`, `README.md`, `docs/LA-116-split-frontend-backend.md`, `configs/README.md`, `configs/.env.loopaware.example`, `configs/.env.loopaware.computercat.example`, `scripts/release.sh`, `scripts/validate-release-workflow.mjs`, `mobile/scripts/validate-mobile-config.mjs`.
- [x] [B038] (P0) Keep release workflow validation inside the repository checkout.
  ### Summary
  GitHub Actions fails in `release-workflow-check` because `scripts/validate-release-workflow.mjs` reads `../agentSkills/gitrelease/scripts/prepare_release.sh`, a machine-local sibling path that is absent from the LoopAware checkout.
  ### Deliverables
  - Remove direct reads of shared Git Release implementation files from LoopAware CI.
  - Validate the tracked release and prepared-release publish adapter contracts at the repository boundary.
  - Keep missing shared release tooling fail-fast at the operator entrypoints without adding fallbacks or CI-only skips.
  - Verify the focused release workflow check, JavaScript lint path, and full CI gate.
  ### Resolution
  Removed the validator's direct read of the machine-local Git Release pipeline and replaced it with repository-owned contract checks for both `scripts/release.sh` and `scripts/publish-release.sh`. The checks now require each adapter's explicit pipeline override, canonical shared pipeline name, executable fail-fast gate, and argument-forwarding `exec`, while the shared Git Release package remains responsible for validating its own pipeline internals. No fallback, conditional skip, duplicate helper, or CI-only checkout was added. Validation passed with `bash -n scripts/release.sh scripts/publish-release.sh scripts/publish-mobile.sh scripts/publish-react-native.sh scripts/deploy.sh`, direct validator execution, `make release-workflow-check`, `git diff --check`, `make lint-js`, and final `make ci` with 454 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/validate-release-workflow.mjs`.
- [x] [B039] (P1) Make release behavior reproducible from the LoopAware checkout.
  Goal:
  Remove the mutable sibling repository from every release, publication, and Pages artifact path.

  Requirements:
  Keep preparation, publication, mobile-package verification, Pages activation, and container publication on the current repository-owned Git Release contract without changing production deploy or store-upload ownership.

  Deliverables:
  - Vendor the current container-and-Pages Git Release executables under `scripts/release/`.
  - Route the Makefile and every release wrapper exclusively through the owned directory.
  - Reject the former sibling path in the release validator.
  - Exercise the owned Pages builder and deployer with distinct source and release commits, an empty `.nojekyll`, source-marker acceptance, and release-commit-marker rejection.

  Validation:
  - `make release-pages-contract-check`
  - `make release-workflow-check`
  - `make test`
  - `make lint`
  - `make ci`

  ### Resolution
  Moved release preparation, container publication, mobile-package verification, and Pages artifact preparation/deployment into the LoopAware checkout and removed the mutable sibling-tool path from the release adapters and validator. Repaired the repository-owned Pages deployer so manifest parsing completes under the supported macOS Bash, added bounded black-box coverage for source-versus-release commit provenance and `.nojekyll`, and added a verification-only Pages artifact path that performs no branch mutation. Validation passed with `make release-pages-contract-check`, `make release-workflow-check`, `make test`, `make lint`, and final `make ci` with 454 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `scripts/release/prepare_container_artifact.sh`, `scripts/release/prepare_pages_artifact.sh`, `scripts/release/prepare_release.sh`, `scripts/release/publish_container_artifacts.sh`, `scripts/release/publish_release.sh`, `scripts/release/release_helper.py`, `scripts/release/deploy_pages_artifact.sh`, `scripts/test-release-tooling.sh`, `scripts/validate-release-workflow.mjs`.

- [x] [B040] (P0) Make deployment readiness provable before production mutation.
  ### Summary
  `make deploy` reached independent late failures for a missing cross-repo env value and malformed gateway Ansible YAML, while the existing local preflight could still pass with mismatched LoopAware-to-Pinguin credentials, incomplete target dependency closure, silently dropped runtime assets, and an unreadable repository-owned Pages deployer. At discovery time, there was no single non-deploying command that exercised the exact published release and gateway target contract.
  ### Deliverables
  - Add one `make deploy-dry-run` entrypoint that validates the exact release tag, published container digests, published Pages artifact, and exact gateway LoopAware backend target without prompting for credentials or contacting production hosts.
  - Validate cross-repo Pinguin and TAuth identities, rendered Compose/Caddy config, selected runtime assets, and complete target dependency closure.
  - Make the real deploy validate its Pages artifact before any backend mutation.
  - Add black-box/static regressions proving the dry run cannot push Pages, prompt for sudo, or execute a remote Ansible play.
  - Document the guarantees and the remote-only checks that remain part of the real deploy/verify sequence.

  ### Resolution
  Replaced the mutable sibling-gateway handoff with a LoopAware-owned deployment controller, ignored operator inventory, production Compose file, and four-phase Ansible task bundle, all under `.mprlab/deploy/`. The dry run preserves the exact release, publication, immutable-image, Pages, and repository-state checks, then validates the app-owned inventory, private runtime env, config audit, and production Compose render without SSH or production contact. The real path reruns local validation before asking for become credentials, proves remote capacity and the shared network/volume/dependencies, verifies exact LoopAware-to-TAuth/Pinguin identities plus authenticated read-only canaries, recreates only `loopaware-api` at the verified digest, and verifies the running image, Pinguin connectivity, and public `/healthz` response before Pages activation. The gateway aggregate can consume the declared task bundle, but app deployment no longer locates, validates, locks, or executes gateway source.
  ### Layout Correction
  The first implementation incorrectly placed the new Compose and Ansible assets in a root `deploy/` directory even though LoopAware's canonical app-owned deployment boundary is `.mprlab/deploy/`. Moved the complete Compose/Ansible tree and ignored operator inventory under `.mprlab/deploy/`, corrected repository and staged-remote relative paths, updated every active consumer, and added a validator rejection for any root `deploy/` tree.
  ### Validation
  Passed shell/Python syntax checks, `git diff --check`, `make config-audit`, `make release-workflow-check`, `make test-unit`, `make deploy-dry-run-contract-check`, the pinned app-owned Ansible local preflight and deploy-playbook syntax check, the gateway generic app-resource validator with every relocated `.mprlab/deploy/ansible/tasks/*` entrypoint, live read-only TAuth/Pinguin dependency canaries, `make test-integration-api` with all 133 API tests, and final `make ci` with all 455 integration tests after the layout correction. No production apply or Pages mutation was run.
  ### Changed Files
  `PLAN.md`, `.gitignore`, `.mprlab/ISSUES.md`, `.mprlab/deploy/resources.yml`, `.mprlab/deploy/docker-compose.yml`, `.mprlab/deploy/ansible/ansible.cfg`, `.mprlab/deploy/ansible/inventory/hosts.yml.example`, `.mprlab/deploy/ansible/playbooks/deploy.yml`, `.mprlab/deploy/ansible/playbooks/preflight-local.yml`, `.mprlab/deploy/ansible/tasks/deploy.yml`, `.mprlab/deploy/ansible/tasks/preflight.yml`, `.mprlab/deploy/ansible/tasks/resolve-image.yml`, `.mprlab/deploy/ansible/tasks/validate.yml`, `.mprlab/deploy/ansible/tasks/verify.yml`, `Makefile`, `README.md`, `cmd/configaudit/main.go`, `cmd/server/main.go`, `cmd/server/routes.go`, `configs/.env.ghttp.computercat.example`, `configs/.env.ghttp.example`, `scripts/deploy.sh`, `scripts/run-app-ansible-deploy.sh`, `scripts/test-deploy-dry-run.sh`, `scripts/validate-release-workflow.mjs`, `scripts/verify-loopaware-dependency-contract.py`, `tests/configs/ghttp.env`, and `tests/specs/api-public.spec.js`.

- [x] [B041] (P1) Make logout redirect observation race-free in the browser harness.
  ### Summary
  Final `make ci` intermittently timed out in `logout-hardening.spec.js` after the page had already reached `/login`, because the shared helper registered its redirect waiter after a fast navigation and converted two expired waiters into an `AggregateError` without rechecking the current URL.
  ### Deliverables
  - Accept an already-completed login redirect before registering asynchronous waiters.
  - Recheck the current URL when both overlay/URL waiters expire so a completed navigation is not reported as a failure.
  - Verify the focused logout hardening path and final `make ci`.

  ### Resolution
  Changed the shared logout observer to accept a completed `/login` navigation before registering waiters and to recheck the current URL after both asynchronous signals expire. The focused 14-test logout hardening suite passed, followed by final `make ci` with all 454 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/helpers/fixtures.js`.

- [!] [B042] (P0) Make the release, publish, and deploy lifecycle fail before durable external mutation.
  ### Summary
  The prior deployment dry-run pass was insufficient operational proof, and the top-level lifecycle had no phase-correct readiness gates. `make publish` could durably mutate GitHub, GHCR, and App Store Connect before discovering that Google Play was disabled or inaccessible; Android `--dry-run` validated only local artifacts and did not authenticate to the Android Publisher API. The deploy dry run could also be weakened by skip flags, and an explicitly selected stale release tag was not required to match repository `HEAD`.
  ### Deliverables
  - Add phase-correct `release-dry-run`, `publish-dry-run`, and `deploy-dry-run` gates; do not claim that unpublished artifacts can pass exact published-deployment verification.
  - Make `make publish` run the same publication preflight before its first external mutation.
  - Add an authenticated transient Google Play edit/track probe whose successful preflight requires confirmed deletion and that catches a disabled API, missing ADC scope, or missing release authority without uploading a bundle or changing a live track.
  - Validate iOS upload inputs, Android signing/artifact inputs, GitHub publication state, container tooling/auth, and npm publication identity before mutation.
  - Reject deploy dry-run skip flags and release tags that do not identify the exact local and remote default-branch commit.
  - Add black-box regressions for ordering, no-mutation behavior, and the previously late Google Play failure.

  ### Progress
  Added phase-correct `release-dry-run`, `publish-dry-run`, and strengthened `deploy-dry-run` gates. Release validation runs the same full CI command as the real release and every real artifact builder in a disposable directory, requires the exact nine-file payload set, locks mobile artifacts to the staging timestamp, reconstructs mobile/container/Pages and React Native inputs from the exact source commit, strips inherited Expo public configuration, and records/verifies the canonical mobile runtime, redirect, and signing identity. It parses the shared env file as strict allowlisted data instead of executable Bash, requires local default-branch and stable-tag state to match origin, and recognizes only the exact already-prepared release on a repeat invocation. Lifecycle goals pin Make to `/bin/sh`, normalize supported inputs as literal values, require canonical Bash 4+, and reject Make no-execute/error-ignore/touch/question modes, shell/startup-hook overrides, exported Bash functions/options, Python/Node startup-path overrides, Docker environment overrides, and raw argument fragments. Git routing requires exactly one canonical origin fetch URL, rejects `remote.origin.pushurl` and `GH_REPO`, verifies that effective fetch/push URLs remain canonical after Git URL rewriting, and permits only an empty `GH_HOST` or `github.com`. Docker-backed integration rejects inherited product destinations, env files, Compose names, remote Docker contexts, and Docker TLS inputs before forcing its own localhost/test stack; release/publication container boundaries independently require a local `unix://` or `npipe://` Docker endpoint.

  Publication validation reverifies each prepared artifact at its mutation boundary, enforces canonical GitHub/GHCR/App Store/Play/npm destinations, proves that the exact container archive loads before GitHub mutation, proves GHCR write authority with confirmed transient-session cleanup, validates the IPA through App Store Connect, and performs an unchanged Play track `PUT` inside a transient edit with confirmed cleanup. The Play check lists existing bundles and rejects used/non-monotonic version codes and active rollouts; real publication replaces the internal track with one exact completed release containing the new version code, commits with `ERROR_IF_IN_REVIEW`, and post-verifies the committed AAB hash and exact single-release track state in a second edit. The edit probe requires a dedicated automation identity because creating an edit can invalidate another edit for that app and identity. Existing npm packages prove token write authority through a verified idempotent public-visibility write; an unbootstrapped package fails closed. npm exact-version integrity, public visibility, and `latest` are post-verified, and a downgrade is rejected before the write probe. GitHub Release metadata/assets, including the container descriptor, and versioned GHCR references are immutable; exact reruns preserve them, missing GitHub assets or a missing version index can be completed from verified content, and any content/digest mismatch or extra image platform fails closed. Container publication rejects an existing malformed or multiplatform `latest` index before rewrite, captures the registry push digest, builds version/`latest` indexes only from `image@digest`, and verifies version, platform, and latest manifests against that digest.

  One Git-common lifecycle lock serializes the phases, and one manifest digest is held through preflight, every provider stage, and the final completion-attestation stage. Store uploads run last, legacy Apple credential aliases are rejected, and ambiguous or partial cross-store success emits an explicit no-blind-retry failure. Only after every provider succeeds does publication upload and redownload-verify deterministic `publication.json`, bound to the manifest digest and completed stages; deploy requires that exact attestation. A completed publish rerun is verification-only, while attestation-upload recovery is an explicit attestation-only action after provider inspection so single-use store uploads are not repeated. Deploy validation rejects partial flags, repository impostors, weakened selections, and mutable provenance; it verifies a once-downloaded release manifest/publication attestation/container descriptor/Pages archive against the source and registry config, pins the registry digest, and validates the app-owned inventory, runtime assets, Compose render, and Ansible task bundle before production contact. Black-box tests cover incomplete inventory, source/runtime/timestamp drift, real and dry-run mode isolation, lock/manifest drift, Make/env/startup/function injection, remote branch/tag and effective Git destination drift, local Docker isolation, prepared-release idempotence, publication completion/recovery, GitHub/GHCR immutability, npm downgrade/latest behavior, ordering, cleanup failure, disabled Play API, Play write denial, used and non-monotonic Play codes, active rollouts, exact Play track replacement and review handling, post-commit verification failure, container load/push provenance, post-preflight checkout mutation, canonical iOS/npm behavior, and the non-deploying app-owned Ansible preflight.

  ### Validation
  Current shell/Node/Python syntax checks, mobile config/typecheck checks, `git diff --check`, and the aggregate `make release-workflow-check` pass. A fresh `make ci` passed config audit, builds, mobile/API boundaries, every focused lifecycle contract, the static workflow validator, test TypeScript checks, Go vet, Go unit tests, and Go race tests, then exited 126 when the managed Codex sandbox denied the integration launcher's `ps` call. An isolated `bash -x` run proved the launcher had accepted the local Unix Docker socket and failed at that first `ps`, before Docker Compose or any product test started. Direct invocations of `make release-dry-run`, `make publish-dry-run`, and `make deploy-dry-run` each failed at the lifecycle lock because this managed workspace intentionally keeps `.git` read-only; the serializer correctly requires a writable Git common directory. No release, publication, provider artifact, or production deployment was attempted.

  Blocked: lifecycle closure requires these LoopAware changes merged into the LoopAware default branch, a new provenance-labeled release prepared and published from that source, and all three phase gates passing in order for that same release. Until then, the complete release-to-production lifecycle is not operationally proven.

  ### Changed Files
  `PLAN.md`, `.dockerignore`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `configs/.env.loopaware.computercat.example`, `configs/.env.loopaware.example`, `mobile/scripts/build-android-bundle.mjs`, `mobile/scripts/build-ios-archive.mjs`, `mobile/scripts/publish-android-play.mjs`, `mobile/scripts/submit-ios.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `scripts/deploy.sh`, `scripts/publish-mobile.sh`, `scripts/publish-preflight.sh`, `scripts/publish-react-native.sh`, `scripts/publish-release.sh`, `scripts/publish.sh`, `scripts/release.sh`, `scripts/release-preflight.sh`, `scripts/release/deploy_pages_artifact.sh`, `scripts/release/docker_identity.sh`, `scripts/release/load_release_env.sh`, `scripts/release/parse_release_env.py`, `scripts/release/prepare_container_artifact.sh`, `scripts/release/prepare_release.sh`, `scripts/release/publish_container_artifacts.sh`, `scripts/release/publish_release.sh`, `scripts/release/record_publication.sh`, `scripts/release/release_helper.py`, `scripts/release/repository_identity.sh`, `scripts/release/run_lifecycle.sh`, `scripts/release/verify_staged_artifacts.py`, `scripts/release/with_lifecycle_lock.sh`, `scripts/test-deploy-dry-run.sh`, `scripts/test-ios-npm-publication.sh`, `scripts/test-lifecycle-orchestration.sh`, `scripts/test-publish-preflight.sh`, `scripts/test-release-tooling.sh`, `scripts/test-staged-release-artifacts.sh`, `scripts/validate-release-workflow.mjs`, and `tests/scripts/run-integration.sh`.

- [x] [B043] (P1) Remove the undeclared `uv` dependency from release workflow validation.
  ### Summary
  PR #277's `Go CI / test` job reaches `make release-pages-contract-check` and fails with `/usr/bin/env: 'uv': No such file or directory`. The repository-owned release helper declares no third-party Python dependencies but uses `uv run --script` as its executable boundary, while the canonical GitHub Actions job installs Python but not `uv`.
  ### Deliverables
  - Make the release helper execute directly with the available Python 3 runtime.
  - Remove obsolete `UV_CACHE_DIR` plumbing from release, publish, preflight, and contract-test callers.
  - Add a regression that rejects reintroducing a `uv` runtime dependency.
  - Pin the GitHub Actions Python version and ensure changes under `scripts/**` trigger the workflow.
  - Pass the exact failed Pages contract, the aggregate release workflow check, and final `make ci`.

  ### Resolution
  Replaced the dependency-free release helper's `uv run --script` boundary with direct Python 3 execution and removed every obsolete `UV_CACHE_DIR` assignment from lifecycle callers and contract fixtures. GitHub Actions now provisions Python 3.11 explicitly before `make ci`, and both push and pull-request filters include `scripts/**` so release-tool-only changes cannot bypass CI. The release tooling test and static workflow validator reject a restored `uv` boundary or missing Python/path-filter contract.

  ### Validation
  `make release-pages-contract-check` passed with a deliberately failing `uv` executable first in `PATH`. `make release-workflow-check`, Python/shell/Node syntax checks, workflow YAML parsing, `git diff --check`, and final `make ci` passed; the final integration run completed all 454 Playwright/API tests.

  ### Changed Files
  `PLAN.md`, `.github/workflows/ci.yml`, `.mprlab/ISSUES.md`, `scripts/publish-mobile.sh`, `scripts/publish-react-native.sh`, `scripts/release-preflight.sh`, `scripts/release/prepare_release.sh`, `scripts/release/publish_container_artifacts.sh`, `scripts/release/publish_release.sh`, `scripts/release/release_helper.py`, `scripts/test-release-tooling.sh`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B044] (P1) Make the lifecycle Bash-function rejection probe portable to Linux CI.
  ### Summary
  PR #277's `lifecycle-orchestration-contract-check` passes on macOS but fails silently on Ubuntu when it expects `/bin/sh` to preserve an injected `BASH_FUNC_git%%` environment entry. Ubuntu's `dash` removes that non-POSIX key before `run_lifecycle.sh` can inspect it; the injected function does not execute, but the test incorrectly requires the runner's rejection message.
  ### Deliverables
  - Deliver the hostile exported-function key to `run_lifecycle.sh` through a shell boundary that preserves it on both macOS and Ubuntu.
  - Keep the production `/bin/sh` launcher probe and the exact rejection/no-execution assertions.
  - Pass the focused lifecycle contract in Ubuntu and locally, the aggregate release workflow check, and final `make ci`.
  ### Resolution
  Kept the production `/bin/sh` execution probe intact and routed only the hostile exported-function rejection probe through Bash with startup files disabled. The injected `BASH_FUNC_git%%` key now reaches `run_lifecycle.sh` consistently on macOS and Ubuntu, so the test still requires the exact fail-closed diagnostic and proves the injected `git` function never executes instead of depending on whether the platform's `/bin/sh` silently removes the key first.
  ### Validation
  `make lifecycle-orchestration-contract-check` passed locally and the complete contract script passed in a clean Ubuntu 24.04 container. `make release-workflow-check`, `bash -n scripts/test-lifecycle-orchestration.sh`, `git diff --check`, and final `make ci` passed; the final integration run completed all 454 Playwright/API specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, and `scripts/test-lifecycle-orchestration.sh`.

- [x] [B045] (P0) Make remote release-tag verification portable to the production Mac.
  Goal:
  Prevent `make release` from failing before preparation when macOS BSD `awk` parses the remote annotated-tag resolver.

  Requirements:
  Keep remote default-branch and stable-tag identity verification fail-closed. Do not retry release or publication while repairing the non-mutating preflight path.

  Deliverables:
  - Replace the parser-ambiguous `awk` ternary with the repository's canonical explicit peeled-tag selection.
  - Exercise a pushed annotated stable tag through the real repository identity boundary.
  - Run the non-mutating release workflow contract on macOS CI with canonical Bash and core utilities so production-Mac portability cannot remain Ubuntu-only.
  - Keep the workflow contract statically enforced by the repository validator.

  Resolution:
  Replaced the parser-ambiguous remote annotated-tag ternary with the repository's explicit peeled-tag `if/else` selection. The lifecycle fixture now pushes an annotated stable tag before repository identity validation, so macOS BSD `awk` executes the previously skipped path. GitHub Actions now has a separate non-mutating macOS 15 release-contract job with pinned Node and Python plus canonical Homebrew Bash/coreutils, and the repository validator scopes and enforces that complete job contract.

  Validation:
  The original expression reproduced the reported BSD `awk` syntax error while the prior lifecycle target and baseline `make ci` passed, proving the false-negative. After the fix, `make lifecycle-orchestration-contract-check` passed on macOS, the same script passed in a clean Ubuntu 24.04 container, workflow YAML parsing and shell syntax checks passed, `make release-workflow-check` passed all six focused suites plus static validation, and final `make ci` passed with all 454 Playwright/API specs. No release, publication, or deployment target was invoked.

  Changed Files:
  `PLAN.md`, `.github/workflows/ci.yml`, `.mprlab/ISSUES.md`, `scripts/release/repository_identity.sh`, `scripts/test-lifecycle-orchestration.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B046] (P0) Surface iOS artifact preparation failures at the failing builder.
  Goal:
  Prevent `make release` and `make release-dry-run` from masking a failed iOS archive step and reporting only a missing-payload inventory error after later artifact builders succeed.

  Requirements:
  Keep the exact canonical nine-file payload gate. Make CocoaPods preparation deterministic and noninteractive, and stop artifact preparation at the first failed builder. Do not allow npx to download undeclared tooling or add a yes/fallback path.

  Deliverables:
  - Lock `pod-install@1.1.0` in the mobile package contract.
  - Include locked development tooling when the production-mode archive copy runs `npm ci`.
  - Keep Expo prebuild and CocoaPods installation on local `npx --no-install` executables.
  - Make `mobile-release-artifacts` stop immediately on an iOS failure without invoking Android.
  - Extend mobile and release workflow validation so the missing-package contract cannot return.

  Resolution:
  Locked `pod-install@1.1.0` in the mobile package and lockfile contract, changed the disposable production-mode archive install to `npm ci --include=dev`, and kept Expo prebuild and CocoaPods installation on local `npx --no-install` executables with closed stdin. Made the mobile release-artifact recipe fail immediately when the iOS builder fails, before Android can run, and added package, lockfile, subprocess, and fail-fast regression checks to the mobile and release validators.

  Validation:
  A clean `NODE_ENV=production npm ci --include=dev` install exposed the locked local `pod-install@1.1.0` executable. `make build-ios` completed Expo prebuild, CocoaPods installation, signed Xcode archive, App Store export, and IPA validation without publishing. `make mobile-check`, `make staged-release-contract-check`, and `make release-workflow-check` passed. Final `make ci` passed with all 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/scripts/build-ios-archive.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B047] (P0) Keep container archive image identity aligned with the staged descriptor.
  Goal:
  Prevent `make release` from failing staged artifact verification when Docker reports an inspect image ID that differs from the saved archive config digest.

  Requirements:
  Keep one canonical container identity contract: the prepared descriptor, staged verifier, publish preflight, and registry checks must use the saved archive config digest. Do not add Docker-version fallbacks or compatibility aliases.

  Deliverables:
  - Write the staged container descriptor image ID from the saved archive config digest.
  - Verify loaded publish images through the saved image archive identity rather than Docker's inspect-only ID.
  - Add release fixture coverage for Docker inspect IDs that differ from saved archive config digests.
  - Verify the focused release workflow gate and full CI.

  Resolution:
  Added a repository release helper that reads the canonical image identity from a Docker archive's config JSON digest, then changed container artifact preparation to write that saved-archive identity into `container.json`. Publish preflight and publish now verify loaded local images by saving the loaded tag back to an archive and comparing the same config digest, while retaining platform checks through Docker inspect.

  Validation:
  Reproduced the production-machine mismatch from the failed staged artifact: Docker inspect reported `sha256:8954...` while the saved archive config digest was `sha256:d220...`. Added fake-Docker release fixtures for both preparation and publish where inspect IDs intentionally differ from archive config digests. `make staged-release-contract-check`, `make publish-preflight-contract-check`, `make release-workflow-check`, and final `make ci` passed with all 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/container_archive_image_id.py`, `scripts/release/prepare_container_artifact.sh`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, `scripts/test-release-tooling.sh`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B048] (P0) Allow attestation sidecars on the mutable container `latest` tag.
  Goal:
  Prevent `make publish` from failing preflight when the existing mutable `ghcr.io/tyemirov/loopaware:latest` index contains one deployable `linux/amd64` manifest plus Docker's `unknown/unknown` attestation sidecar.

  Requirements:
  Keep immutable version and versioned platform tags strict. Only relax the mutable `latest` preflight enough to accept attestations that point at the single deployable `linux/amd64` digest; do not accept multiple deployable platforms as the canonical publish state.

  Deliverables:
  - Treat Docker attestation manifests on `latest` as sidecars rather than deployable platform entries.
  - Preserve the single `linux/amd64` deployable image invariant for existing mutable `latest`.
  - Add publish preflight fixture coverage for the real registry shape.
  - Verify focused release workflow checks and full CI.

  Resolution:
  Changed the mutable `latest` preflight parser so `unknown/unknown` Docker attestation manifests are accepted only when they declare `vnd.docker.reference.type=attestation-manifest` and point at the single deployable `linux/amd64` digest. Existing immutable version and versioned platform tag checks still require exact prepared image identity, and an extra deployable platform on `latest` still fails.

  Validation:
  Verified the live `ghcr.io/tyemirov/loopaware:latest` index contains one `linux/amd64` manifest plus one `unknown/unknown` attestation manifest. Added publish-preflight fixture coverage for that shape and retained the failure case for a real extra `linux/arm64` deployable manifest. `make publish-preflight-contract-check`, `make release-workflow-check`, and final `make ci` passed with all 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B049] (P0) Make seeded dashboard authentication atomic with header readiness.
  Goal:
  Prevent the black-box integration suite from intermittently failing with `loopaware.header_missing` when the dashboard redirects between the helper's header-readiness check and its seeded MPR UI authentication call.

  Requirements:
  Keep authentication at the browser boundary and preserve real navigation behavior. Perform readiness detection and seeded authentication in one browser evaluation so navigation cannot remove the header between those operations. Do not increase timeouts or add blind delays.

  Deliverables:
  - Replace the split readiness/evaluation sequence with one observable browser readiness operation that authenticates the current header.
  - Remove retry constants and delay logic made obsolete by the atomic operation.
  - Exercise the change through the black-box dashboard integration suite and final CI.

  Validation:
  Reproduce the baseline `loopaware.header_missing` failure, then run the dashboard integration surface and final `make ci`.

  Resolution:
  Replaced the split header-readiness wait and seeded authentication evaluation with one browser-side readiness operation that authenticates the currently bound MPR UI header. Removed the obsolete retry count, delay, and navigation-error string matching so dashboard redirects remain real while the test boundary no longer observes a stale header reference.

  Validation Results:
  Baseline `make ci` and a canonical integration rerun reproduced `loopaware.header_missing` in two different dashboard tests. After the fix, `make lint` passed and `make test-integration-all` passed all 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, and `tests/helpers/fixtures.js`.

- [x] [B050] (P0) Make remote release refs authoritative and transactional.
  Goal:
  Prevent a local-only or replayed release tag from blocking preparation, and prevent publication from advancing `origin/master` without publishing the matching release tag.

  Requirements:
  Treat remote stable tags as the durable release source of truth. Local tags and `.git/mprlab-release` state are transient preparation state. Preserve only the one exact pending local release tag directly above the current remote default branch; discard other unpublished local stable tags and force local stable tags to the remote targets. Publish the release commit and tag in one atomic Git transaction. Do not add compatibility reads or preserve the aborted untagged release shape.

  Deliverables:
  - Synchronize stable local tags from `origin` before release-state validation.
  - Delete stale or unpublished local stable tags except the exact pending prepared release at `HEAD`.
  - Push the default branch and release tag through one `git push --atomic` operation.
  - Add contract coverage proving a tag rejection cannot advance the remote default branch.
  - Remove the aborted untagged `v0.7.44` CHANGELOG section as a bounded forward migration.
  - Document the remote-authoritative transactional contract.

  Validation:
  Run lifecycle orchestration, release tooling, static release workflow validation, and final `make ci`.

  Resolution:
  Release-state validation now reads the remote default branch and stable tags first, deletes unpublished local stable tags except the one exact pending prepared release directly above the remote default branch, and force-synchronizes all remote stable tags in one fetch. Prepared local tags and `.git/mprlab-release` remain transient inputs. Publication now sends every required default-branch and tag refspec through one `git push --atomic`, so a rejected tag cannot leave the remote branch advanced. Removed the aborted untagged `v0.7.44` CHANGELOG section so the next release rebuilds that version from the current remote source.

  Validation Results:
  Added lifecycle fixtures for missing, stale, wrong-target, and exact-pending local tags. Added a bare-repository pre-receive rejection that proves the default branch remains unchanged when the tag is rejected, plus a success fixture requiring both refs in one receive transaction. `make lifecycle-orchestration-contract-check`, `make release-pages-contract-check`, and `make release-workflow-check` passed. After restarting Docker Desktop to recover its containerd metadata store, final `make ci` passed all release contracts, Go race checks, and 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `CHANGELOG.md`, `README.md`, `scripts/release/prepare_release.sh`, `scripts/release/release_helper.py`, `scripts/release/repository_identity.sh`, `scripts/test-lifecycle-orchestration.sh`, `scripts/test-release-tooling.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B051] (P0) Fail closed while building the React Native release artifact.
  Goal:
  Prevent the exact-commit React Native artifact builder from reporting success and staging a package without compiled outputs after its clean dependency install fails.

  Requirements:
  Run package commands from inside the disposable exact-commit checkout and stop at the first failed command. Keep the canonical scoped package identity and lockfile; do not add aliases, fallbacks, or compatibility handling for temporary directory names.

  Deliverables:
  - Run the clean install, typecheck, build, verification, and final pack from the disposable package checkout.
  - Make the artifact recipe fail immediately when any package command fails.
  - Add black-box contract coverage proving a failed clean install cannot invoke later package stages or create a tarball.
  - Strengthen static release validation for the fail-fast working-directory contract.

  Validation:
  Reproduce the original false-success boundary, run the real exact-commit package artifact target, focused staged/release workflow checks, and final `make ci`.

  Resolution:
  Made the exact-commit React Native artifact recipe fail immediately and run its clean install, typecheck, build, verification, and pack commands from inside the disposable package checkout. The static release validator now enforces that fail-fast working-directory contract and rejects the broken temporary-directory `npm --prefix` form. Added a black-box staged-artifact fixture that fails the disposable clean install and proves no later npm command runs and no package is created.

  Validation Results:
  Reproduced the original target returning success while staging a three-file package without `dist/`. The new regression failed against that behavior and passed after the repair. A real exact-commit artifact build produced the canonical five-file package with `dist/index.js` and `dist/index.d.ts`. `make staged-release-contract-check`, `make release-workflow-check`, `git diff --check`, and final `make ci` passed; the final integration run completed all 454 Playwright/API specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B052] (P0) Follow the GHCR Bearer challenge during push-authority preflight.
  Goal:
  Let `make publish` prove GHCR write authority with valid GitHub Package credentials instead of failing when the registry correctly returns its initial authentication challenge.

  Requirements:
  Require the canonical GHCR Registry v2 Bearer challenge, exchange the configured GitHub credentials for the exact repository `pull,push` scope, and use only that scoped Bearer token for the temporary upload session and cleanup. Reject unexpected realms, services, scopes, redirects, or direct Basic upload authorization; do not add alternate authentication paths.

  Deliverables:
  - Parse and validate the GHCR `WWW-Authenticate` challenge returned by the upload endpoint.
  - Exchange the GitHub username and token for a repository-scoped registry Bearer token.
  - Create and delete the preflight upload session with Bearer authorization while keeping credentials out of command arguments and logs.
  - Add black-box and static contract coverage for the challenge, token exchange, authenticated upload creation, cleanup, and rejection boundaries.

  Validation:
  Reproduce the original HTTP 401 boundary, run the focused publish-preflight and release workflow checks, and run final `make ci`.

  Resolution:
  Changed the GHCR write-authority preflight to start without credentials, require the registry's canonical Bearer challenge, and validate its trusted realm, service, and repository `pull` scope. The preflight now exchanges GitHub credentials for the explicit repository `pull,push` scope, uses only the returned Bearer token to create and delete the temporary upload session, and rejects upload locations outside the exact GHCR repository path. GitHub credentials and the scoped registry token stay in curl configuration input instead of command arguments or logs.

  Validation Results:
  Reproduced GHCR's live HTTP 401 challenge and confirmed it advertises `https://ghcr.io/token`, service `ghcr.io`, and repository `pull` scope. Added a four-request black-box contract for the unauthenticated challenge, authenticated token exchange, Bearer upload creation, and Bearer cleanup, plus rejection coverage for an untrusted realm and off-registry upload location. `make publish-preflight-contract-check`, `make release-workflow-check`, `git diff --check`, and final `make ci` passed; the final integration run completed all 454 Playwright/API specs. An earlier final-CI attempt was invalidated by an aborted Docker Desktop VM filesystem journal; after restarting Docker Desktop and removing that failed run's isolated stack, the clean rerun passed.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B053] (P0) Rebuild the release-preflight fixes on clean history and parse GHCR challenges semantically.
  Goal:
  Keep the aborted local `v0.7.44` release commit out of the proposed change while accepting valid GHCR Bearer challenges regardless of authentication-parameter order or optional whitespace.

  Requirements:
  Build the replacement branch directly from `origin/master` without rewriting history. Parse exactly one Bearer challenge into the canonical `realm`, `service`, and `scope` parameters, reject missing, duplicate, or unknown parameters, and keep exact value validation. Do not preserve the positional parser or the aborted changelog entry.

  Deliverables:
  - Reapply the B051 and B052 implementation without the aborted release commit or `v0.7.44` changelog section.
  - Parse Bearer authentication parameters independently of their order and optional whitespace.
  - Reject malformed challenges and challenges with missing, duplicate, or unknown parameters.
  - Add black-box coverage for reordered valid parameters and duplicate-parameter rejection.
  - Update static release validation for the semantic parsing contract.

  Validation:
  Run the focused staged-artifact, publish-preflight, and release-workflow contracts, verify the branch ancestry/diff excludes `CHANGELOG.md`, and run final `make ci`.

  Resolution:
  Rebuilt the release-preflight changes on `bugfix/B053-rebuild-release-preflight` directly from `origin/master`, leaving the aborted local `v0.7.44` release commit and changelog section outside the proposed history. Reapplied the fail-fast exact-commit React Native package build and the GHCR Bearer token exchange. Replaced the positional GHCR challenge regex with strict authentication-parameter parsing that accepts canonical parameters in any order with optional whitespace, requires exactly `realm`, `service`, and `scope`, rejects missing, duplicate, unknown, or malformed parameters, and preserves exact trusted-value validation.

  Validation Results:
  Baseline `make ci` passed before implementation. `make staged-release-contract-check publish-preflight-contract-check release-workflow-check` passed with black-box coverage for canonical and reordered challenges plus untrusted, missing, duplicate, and unknown parameter rejection. The ancestry audit reported `aborted-release-ancestor=no`, the diff audit reported `changelog-diff=no`, and `git diff --check` passed. Final `make ci` passed all release contracts, Go race checks, and 454 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B054] (P0) Accept GHCR's current repository-scoped upload session location.
  Goal:
  Let `make publish` complete its non-pushing GHCR authority check when the registry returns its current singular `blobs/upload/<session>` location after creating the temporary upload session.

  Requirements:
  Treat the returned location as a security boundary: require HTTPS on `ghcr.io`, the exact target repository, the current singular upload namespace, and one opaque session path segment. Reject cross-origin, wrong-repository, malformed, query-bearing, or obsolete plural locations. Keep the upload-creation request on the Registry v2 `blobs/uploads/` endpoint and use the validated returned location verbatim for cleanup.

  Deliverables:
  - Parse and validate the upload-session location semantically instead of comparing it with the obsolete plural response prefix.
  - Add black-box coverage for GHCR's live absolute location shape and rejection of untrusted and obsolete locations.
  - Update the static release-workflow contract for the singular returned-location namespace.

  Validation:
  Reproduce the reported absolute GHCR location in the publish-preflight fixture, run the focused publish-preflight and release-workflow checks, and run final `make ci`.

  Resolution:
  Replaced the obsolete plural-prefix comparison with strict semantic validation of GHCR's current absolute upload-session location. The preflight now requires HTTPS on the exact `ghcr.io` authority, the target repository's singular `blobs/upload/` namespace, and one safe opaque session segment, then sends the cleanup DELETE to that validated URL. Relative, cross-origin, wrong-repository, query-bearing, and obsolete plural response locations are rejected; the Registry v2 upload-creation request remains on `blobs/uploads/`.

  Validation Results:
  Reproduced the reported `https://ghcr.io/v2/tyemirov/loopaware/blobs/upload/16.<uuid>` response in the black-box fixture and verified exact-URL cleanup plus rejection of untrusted-origin, wrong-repository, obsolete-plural, and query-bearing locations. `bash -n`, `git diff --check`, `node scripts/validate-release-workflow.mjs`, and `make publish-preflight-contract-check release-workflow-check` passed. The initial clean baseline completed 454 specs and hit a transient browser-context teardown timeout on the final spec; final `make ci` passed all release contracts, Go race checks, and all 455 Playwright/API integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B055] (P0) Recover release preparation from stale unpublished changelog sections.
  Goal:
  Let `make release` reuse the next remote-authoritative version when an earlier failed publication left release commits and duplicate changelog sections on the default branch without publishing the corresponding remote tag.

  Requirements:
  Keep remote stable tags authoritative for version selection. For the one selected unpublished version, require generated notes to identify that exact version, delete every stale changelog section for it, and insert one regenerated canonical section. Do not preserve conflicting sections, bump around unpublished state, or add alternate compatibility paths. Exclude release-bookkeeping commits from generated release notes.

  Deliverables:
  - Require `insert-changelog` to receive and validate the selected version.
  - Replace all stale sections for that exact version while preserving other release sections.
  - Omit `Release vMAJOR.MINOR.PATCH` bookkeeping subjects from generated notes.
  - Add black-box coverage reproducing multiple stale headings with different dates and content.
  - Update the static release-workflow contract for the canonical recovery path.

  Validation:
  Reproduce the duplicate unpublished-version headings in a repository fixture, run the focused release workflow checks, and run final `make ci`.

  Resolution:
  Kept remote stable tags authoritative, so the unpublished `v0.7.44` version remains the next release instead of being skipped. The release workflow now passes that exact selected version into changelog insertion, requires the generated notes heading to match it, removes every existing canonical section for that unpublished version, and inserts one regenerated section while preserving `Unreleased` and all other releases. Release-bookkeeping commit subjects are excluded from generated notes.

  Validation Results:
  Baseline `make ci` passed all 455 Playwright/API integration specs. The black-box release fixture reproduced two stale `v1.2.3` headings with different dates and content, replaced them with one canonical section, preserved `Unreleased` and `v1.2.2`, omitted the stale text and `Release v1.2.3` commit subject, and rejected a mismatched requested version. Applying the helper to a disposable clone of the actual repository replaced both stale `v0.7.44` sections with one and produced zero release-bookkeeping bullets. `make release-workflow-check`, `git diff --check`, and final `make ci` passed; final CI included all release contracts, Go race checks, and all 455 integration specs.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/prepare_release.sh`, `scripts/release/release_helper.py`, `scripts/test-release-tooling.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B056] (P0) Use the standard Docker flow for GHCR publication.
  Goal:
  Publish LoopAware containers through GHCR's supported Docker client path without maintaining a parallel Registry v2 implementation.

  Requirements:
  Authenticate with `docker login ghcr.io --username ... --password-stdin` during container publication preflight and publication. Let the existing `docker push` perform the real push-authority check during publication. Delete the manual Bearer challenge, token exchange, upload-session creation, upload-location parsing, and cleanup logic without preserving a compatibility path.

  Deliverables:
  - Remove all direct GHCR Registry API calls from container publication.
  - Use one standard Docker login path for preflight and publication.
  - Keep preflight non-publishing while validating prepared archive loadability and Docker authentication.
  - Cover successful login, rejected login, non-pushing preflight, and normal Docker push in the black-box publication fixture.
  - Update the static release-workflow contract to reject manual Registry API logic.

  Validation:
  Run the focused publish-preflight and release-workflow checks, verify the obsolete Registry API strings are absent, and run final `make ci`.

  Resolution:
  Deleted the custom GHCR Registry v2 implementation in full. Container preflight and publication now share one canonical `docker login ghcr.io --username ... --password-stdin` path; preflight stops after artifact, remote-state, and authentication checks, while publication proves push authority through the existing `docker push`. The fixture no longer simulates Bearer challenges, token exchange, upload sessions, response locations, or cleanup.

  Validation Results:
  Baseline `make ci` passed all release contracts, Go race checks, and 455 Playwright/API integration specs. The focused black-box fixture passed successful Docker login, rejected Docker login, non-pushing preflight, prepared archive loadability, and normal Docker push coverage. `bash -n`, `git diff --check`, `node scripts/validate-release-workflow.mjs`, and `make publish-preflight-contract-check release-workflow-check` passed. Final `make ci` passed all release contracts, Go race checks, and all 455 integration specs. No real registry login or publication was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B057] (P0) Validate the exact iOS artifact with App Store Connect API-key authentication.
  Goal:
  Restore `make publish` by removing the unsupported App Store Connect provider-list operation from the iOS publication preflight.

  Requirements:
  Use one canonical API-key-authenticated `altool --validate-app` operation against the prepared IPA before upload. Delete the partial credential-only preflight and its `--preflight-only` mode instead of preserving an alias, fallback, or compatibility path.

  Deliverables:
  - Make mobile publication preflight validate the exact prepared IPA without calling `altool --list-providers`.
  - Make the lower-level iOS submission target validate the exact artifact before uploading it.
  - Add black-box and static release-contract coverage that rejects provider listing and requires exact IPA validation.
  - Document the canonical App Store Connect preflight boundary.

  Validation:
  Run the focused iOS/npm publication contract, mobile config checks, aggregate release workflow checks, a live non-uploading App Store Connect validation against the prepared IPA, and final `make ci`.

  Resolution:
  Removed the credential-only iOS preflight and its `altool --list-providers` call. Mobile publication and the lower-level `make submit-ios` path now use the existing hash-verified exact-IPA `altool --validate-app` operation before upload. Updated the black-box fixtures and static validators to require that canonical operation and reject restoration of provider listing or the partial iOS `--preflight-only` mode.

  Validation Results:
  Focused iOS/npm publication, mobile, publish-preflight, and aggregate release-workflow checks passed; final `make ci` passed all release contracts, Go race checks, and 455 Playwright/API integration specs. PR #289 passed both required GitHub checks and merged to `master`. A clean `make release && make publish` run prepared the signed `v0.7.44` IPA, and the live API-key-authenticated `altool --validate-app` operation passed with verified App Store Connect authority. Publication then stopped at the subsequent npm authority preflight recorded as B058; no store artifact was uploaded.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `mobile/scripts/submit-ios.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `scripts/publish-mobile.sh`, `scripts/test-ios-npm-publication.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B058] (P0) Prove npm publication authority at the prepared package boundary.
  Goal:
  Restore `make publish` after iOS validation by replacing the broad npm user-package listing with a package-scoped write-authority check for `@loopaware/react-native`.

  Requirements:
  Use the existing idempotent `npm access set status=public @loopaware/react-native` operation as the canonical package-scoped authority proof. Delete the `npm whoami` plus `npm access list packages <user>` path instead of preserving a fallback, alias, or second authority check.

  Deliverables:
  - Remove the broad npm identity package-list query from publication preflight.
  - Keep the existing package existence, visibility, exact integrity, monotonic version, dry-run, and post-publication checks.
  - Add black-box and static contract coverage that rejects restoration of user package listing and proves write denial fails before publication.
  - Document the package-scoped npm authority boundary.

  Validation:
  Run the focused iOS/npm publication and release-workflow checks, verify the live package-scoped authority command with the configured token, run final `make ci`, and successfully run `make release && make publish` from clean canonical `master`.

  Resolution:
  Removed the broad `npm whoami` plus `npm access list packages <user>` sequence. The existing idempotent package-scoped public-status write is now the single authority proof, while the existing package existence, visibility, exact integrity, monotonic version, dry-run, and post-publication checks remain in place. Updated the black-box fixture to fail before publication when that write is denied, and updated the static contract to reject restoration of either broad identity operation.

  Validation Results:
  The live package-scoped `npm access set status=public @loopaware/react-native` command succeeded with the configured granular token and returned the canonical public package status. Focused iOS/npm publication, publish-preflight, and aggregate release-workflow checks passed. Final `make ci` passed all release contracts, Go race checks, and all 455 Playwright/API integration specs. PR #290 passed both required GitHub checks and merged to `master`. A clean `make release && make publish` run passed the live npm authority preflight; the existing `@loopaware/react-native@0.1.0` registry integrity matched the prepared tarball, the package was public, and `latest` already pointed to `0.1.0`. Publication then stopped at the subsequent GHCR manifest-shape verifier recorded as B059; no npm or mobile store upload was required or performed.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `scripts/publish-react-native.sh`, `scripts/test-ios-npm-publication.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B059] (P0) Push the canonical single-platform manifest to GHCR.
  Goal:
  Restore container publication by ensuring the versioned `linux/amd64` tag contains the deployable image manifest that the immutable registry verifier expects, not BuildKit's enclosing OCI index and attestation sidecar.

  Requirements:
  Use the standard Docker platform-specific push operation for the prepared `linux/amd64` image. Keep one strict registry shape and delete any need to accept an OCI index at the versioned platform tag; do not add a fallback or dual-shape verifier.

  Deliverables:
  - Push the versioned platform tag with explicit `--platform linux/amd64` selection.
  - Preserve exact prepared config-digest verification before and after the push.
  - Add black-box and static release-contract coverage that requires the platform-specific Docker push.
  - Document why the platform tag excludes the enclosing BuildKit index and attestations.

  Validation:
  Run focused publish-preflight and release-workflow checks, run final `make ci`, inspect the live GHCR platform tag shape after publication, and successfully run `make release && make publish` with a fresh release identity.

  Resolution:
  Replaced the ordinary versioned platform push with `docker push --platform linux/amd64`, so GHCR receives the prepared deployable image manifest instead of BuildKit's enclosing OCI index and attestation sidecar. Kept the existing strict single-manifest config-digest verifier as the only accepted platform-tag contract. The black-box fixture rejects a push without the exact platform selection, and the static workflow validator requires it.

  Validation Results:
  Live `v0.7.44` publication reproduced the noncanonical index failure before the fix. Focused publish-preflight and aggregate release-workflow checks passed, followed by `make ci` with all release contracts, Go race checks, and 455 Playwright/API integration specs. PR #291 passed both required GitHub checks and merged to `master`. Live `v0.7.45` proved the corrected platform push and index creation. The final `make release && make publish` command completed successfully for `v0.7.46`; live GHCR inspection confirmed `v0.7.46-linux-amd64` is one OCI image manifest with prepared config `sha256:e54ec04cbe53414365cd0ba8d4be62fc1048a7073516ad7f4da9a40405a53b0c`, while `v0.7.46` and `latest` each contain exactly one `linux/amd64` entry at deployable digest `sha256:8ea85bdda40ef7160aff6e1c307ec8e510d3e8df9f423cd06219187f48e69bfe`.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `scripts/release/publish_container_artifacts.sh`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B060] (P0) Replace the Google Play internal track with one completed release.
  Goal:
  Complete mobile publication by sending the canonical Google Play track shape instead of appending a second completed release that the Android Publisher API rejects.

  Requirements:
  Publish one exact completed internal-track release containing the new prepared version code. Reject active or manual rollout states before upload, but do not retain obsolete completed release objects, metadata, or version codes in the replacement track.

  Deliverables:
  - Replace the existing completed release with the exact new completed release in the Play track update.
  - Post-verify that the committed track contains exactly that one release and version code.
  - Add black-box and static release-contract coverage that rejects completed-release append behavior.
  - Correct the release runbook and prior lifecycle contract note to describe replacement semantics.

  Validation:
  Run the focused publish-preflight and mobile configuration checks, run final `make ci`, inspect the live Play internal track, and successfully run `make release && make publish` with a fresh release identity because iOS build `206389225` was already accepted before the `v0.7.45` Android failure.

  Resolution:
  Replaced the internal-track update payload with one canonical completed release containing only the prepared version code. Existing completed release objects are validated but not retained; active or manual rollouts still fail before upload. Post-publication verification now requires the committed track to contain exactly the new completed release. Black-box coverage proves the outgoing payload omits the old release and rejects a provider response that retains it, while the static workflow validator rejects restoration of append behavior.

  Validation Results:
  Live `v0.7.45` publication reproduced `Only one completed release is allowed` after App Store Connect accepted build `206389225`; a transient inspection confirmed Google Play remained unchanged at version code `205912845`. Focused publish-preflight, mobile config, and aggregate release-workflow checks passed, followed by `make ci` with all release contracts, Go race checks, and all 455 Playwright/API integration specs. PR #292 passed the macOS release-contract and full test checks and merged to `master`. The exact `make release && make publish` command then completed successfully for `v0.7.46`: App Store Connect accepted fresh build `206391477` with delivery UUID `d3eba9e4-842b-48e0-b01d-7e9a4f2147b4`, Google Play committed edit `06256342907665238563`, and a new transient inspection confirmed the internal track contains exactly one completed `2026.7.16` release at version code `206391477` with AAB hash `9d5bede44a267eeba0c6f8afc2d245bb58b5a474662c773704b3e453e710f25c`. The immutable `publication.json` attestation records every provider stage complete.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `mobile/scripts/publish-android-play.mjs`, `scripts/test-publish-preflight.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B061] (P0) Replace the raw Ansible become prompt with the gateway credential boundary.
  Goal:
  Keep `make deploy` on the canonical app-owned deployment controller while removing the unexplained LoopAware-only `BECOME password:` prompt.

  Requirements:
  Prompt explicitly for `Gateway sudo password:` only when the operator has not supplied the canonical local password file. Pass the credential through a temporary private file, remove it after Ansible exits, and never restore `--ask-become-pass`.

  Deliverables:
  - Replace Ansible's raw interactive become flag with the same explicit gateway sudo-password boundary used by the aggregate controller.
  - Preserve the non-interactive `LOOPAWARE_ANSIBLE_BECOME_PASSWORD_FILE` contract.
  - Add black-box coverage for prompt text, password-file handoff, cleanup, and the absence of `--ask-become-pass`.
  - Add a static release-contract rejection for the raw prompt path and document the operator-facing credential name.

  Validation:
  Run the focused deploy dry-run contract, aggregate release-workflow check, shell syntax and diff checks, then final `make ci`. Do not run production deployment.

  Resolution:
  Removed LoopAware's explicit `--ask-become-pass` handoff, which exposed Ansible's unexplained `BECOME password:` text. The app-owned controller now reads an interactive credential through the explicit `Gateway sudo password:` boundary, passes it through a private temporary password file, deletes that file on exit, and preserves the canonical non-interactive password-file input. Black-box coverage proves the exact prompt, password-file handoff and cleanup, while the static workflow contract rejects restoration of the raw Ansible prompt path.

  Validation Results:
  `bash -n scripts/run-app-ansible-deploy.sh scripts/test-deploy-dry-run.sh`, `git diff --check`, `make deploy-dry-run-contract-check`, and `make release-workflow-check` passed. Final `make ci` passed config audit, builds, mobile and package checks, release and deployment contracts, Go tests and race tests, and all 455 Playwright/API integration specs. No production deployment or Pages activation was executed.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `scripts/run-app-ansible-deploy.sh`, `scripts/test-deploy-dry-run.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B062] (P0) Recover an untagged release commit idempotently.
  Goal:
  Let `make release && make publish` converge when the remote default branch already contains the exact canonical release commit but the matching stable tag and prepared manifest were never created.

  Requirements:
  Treat the one exact `Release vMAJOR.MINOR.PATCH` commit as pending release state only when it directly follows the source commit, changes only `CHANGELOG.md`, and its changelog is the canonical transformation for the remotely selected next version. Rebuild artifacts from the source parent, create the missing local tag and manifest without creating a second release commit, and reject every conflicting shape. Keep remote stable tags authoritative and add no fallback or compatibility path.

  Deliverables:
  - Recognize and validate the exact untagged release-commit state before artifact preparation.
  - Preserve source-parent provenance in real and dry-run artifact builds.
  - Reuse the existing release commit and create only the missing pending tag and manifest.
  - Add black-box coverage for recovery, source provenance, and a second idempotent invocation.
  - Update the static release contract and operator documentation.

  Validation:
  Reproduce a remote default branch containing `Release v1.2.3` with only remote tag `v1.2.2`, run the real release preparation boundary twice, run focused release workflow checks, and run final `make ci`. Do not publish providers or deploy production.

  Resolution:
  Release preparation now recognizes only the exact untagged commit for the remotely selected next version: it must have one source parent, change only `CHANGELOG.md`, and equal the canonical changelog transformation generated from that parent. Recovery rebuilds all payloads from the source parent, reuses the existing release commit, and creates the missing annotated tag and manifest without a second release commit. Release dry-run carries the same source provenance, remote-tag synchronization preserves an exact pending local tag even when its commit already reached the remote default branch, and deploy now directs an untagged operator through both release and publish phases.

  Validation Results:
  The pre-change `make ci` baseline passed all lifecycle gates and 455 integration specs. The black-box release fixture reproduced remote `master` at untagged `Release v1.2.3` with remote tag `v1.2.2`, proved dry-run selected the source parent, rejected conflicting changelog state, recovered the tag and nine-payload manifest without moving `HEAD`, and made the second invocation verification-only. The lifecycle fixture proved an exact pending local tag survives when its commit is pushed separately. Shell syntax checks, `git diff --check`, static release validation, focused `make staged-release-contract-check`, `make lifecycle-orchestration-contract-check`, aggregate `make release-workflow-check`, and final `make ci` passed; final CI included Go race checks and all 455 Playwright/API integration specs. No provider publication, Pages activation, or production deployment was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `scripts/deploy.sh`, `scripts/release-preflight.sh`, `scripts/release/prepare_release.sh`, `scripts/release/repository_identity.sh`, `scripts/test-lifecycle-orchestration.sh`, `scripts/test-staged-release-artifacts.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B063] (P0) Make protected dashboard authentication readiness event-driven.
  Goal:
  Prevent a cold or delayed initial `mpr-ui` load from redirecting an authenticated dashboard test to `/login` and leaving dashboard hydration waiting on elements that cannot appear there.

  Requirements:
  Drive protected-page authentication settling from the public `mpr-ui` bootstrap status transition. Remove the fixed three-second settle timer and the test harness's two-attempt login recovery. Do not increase timeouts, add blind delays, or add a fallback path.

  Deliverables:
  - Add black-box browser coverage that delays the initial `mpr-ui` bundle beyond the former settle interval and still reaches a hydrated authenticated dashboard.
  - Treat the terminal `mpr-ui` bootstrap status as the protected-page readiness signal.
  - Require seeded dashboard authentication to complete on the requested path before dashboard hydration begins.
  - Delete the obsolete login-redirect retry and explicit-logout cleanup from the shared fixture.

  Validation:
  Reproduce the cold-load boundary through the new browser scenario, run the focused browser integration gate, and run final `make ci` without changing the Playwright timeout.

  Resolution:
  Removed the fixed protected-page authentication settle timer and made the terminal public `mpr-ui` bootstrap status the redirect decision boundary. Authenticated browser fixtures now seed the canonical TAuth restore hint and require the authenticated requested route before dashboard hydration; the obsolete login retry and explicit-logout cleanup paths were deleted. Reload coverage now waits for the current dashboard bootstrap instead of starting a competing navigation.

  Validation Results:
  - Before the fix, the new cold-bootstrap regression reproduced the 90-second dashboard account hydration timeout while the other 455 browser scenarios passed.
  - `make test-integration`: 456 passed in 4.3 minutes.
  - `make ci`: passed, including 456 browser scenarios in 3.4 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `web/header-auth.js`, `tests/helpers/fixtures.js`, `tests/specs/header-auth-state.spec.js`, and `tests/specs/dashboard-auto-logout.spec.js`.

- [x] [B064] (P1) Restore authentication before inspecting protected-page assets.
  Goal:
  Ensure dashboard and dashboard-preview asset checks validate the requested protected page instead of racing an authentication redirect to `/login`.

  Requirements:
  Protected asset inspection must restore the seeded TAuth session and reach the authenticated requested route before asserting CDN assets. Do not add retries, blind waits, fallback inspection paths, or timeout increases.

  Deliverables:
  - Make the protected asset helper use the canonical authenticated-page restoration contract.
  - Add black-box assertions that the dashboard and each protected preview remain on their requested routes while assets are inspected.
  - Reproduce the pre-fix redirect race deterministically and prove the corrected helper cannot validate `/login` by mistake.

  Validation:
  Run the focused protected asset scenarios, the full browser integration gate, and final `make ci`.

  Resolution:
  Split seeded authentication readiness into the mpr-ui session boundary and the LoopAware dashboard binding. Protected asset inspection now always restores the seeded TAuth session, waits for authenticated mpr-ui state on the exact requested route, and only then inspects CDN assets. Removed the obsolete session-restoration opt-out.

  Validation Results:
  - The deterministic pre-fix regression failed all four protected asset cases: `/app` redirected to `/login`, while the three preview pages remained unauthenticated; the other 452 browser scenarios passed.
  - `make lint-js`: passed.
  - `make test-integration`: passed all 456 browser scenarios in 3.9 minutes.
  - `make ci`: passed all release and lifecycle contracts, Go tests with race detection, and 456 browser scenarios in 3.6 minutes; the four protected asset cases completed in 285–372 milliseconds.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/helpers/fixtures.js`, and `tests/specs/header-auth-state.spec.js`.

  Follow-up Review (2026-07-18):
  The first resolution restored correct protected-route behavior but constructed mpr-ui's private `tauth.restore.v1:*` storage key directly. mpr-ui v3.11.1 already publishes `MPRUI.testing.authenticate(host, profile)` for browser suites that seed backend sessions; that helper drives the mounted controller, emits the normal auth lifecycle, and owns restore-hint persistence.

  Follow-up Requirements:
  - Seed authenticated browser state exclusively through `MPRUI.testing.authenticate()`.
  - Delete LoopAware's restore-key prefix, value, and local-storage construction.
  - Preserve exact requested-route and authenticated-state assertions so protected asset checks cannot inspect `/login`.

  Follow-up Resolution:
  Replaced LoopAware's private restore-key construction with the public `MPRUI.testing.authenticate()` browser fixture. The helper mounts mpr-ui on a stable `/privacy` page in the target browser context, lets mpr-ui own its normal authenticated lifecycle and restore-hint persistence, then closes that fixture page before navigating the still-cold target page. Protected checks continue to require authenticated mpr-ui state on the exact requested route. The long-idle login scenario now seeds its stale restore state through the same public fixture.

  Follow-up Validation Results:
  - Before the follow-up fix, the new lifecycle regression received authenticated event paths `['/app']` instead of an mpr-ui fixture event on `/privacy`; the other 456 browser scenarios passed.
  - `make lint-js`: passed after asserting the public `data-mpr-auth-status` host state instead of assuming an internal helper return shape.
  - `make test-integration`: passed all 457 browser scenarios in 4.0 minutes.
  - `make ci`: passed all release and lifecycle contracts, JavaScript type checks, Go tests with race detection, and all 457 browser scenarios in 4.2 minutes.
  - After merging current `master` with B065, `make ci` passed the updated release and lifecycle contracts, JavaScript type checks, Go tests with race detection, and all 457 browser scenarios in 4.3 minutes.

  Follow-up Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/helpers/fixtures.js`, and `tests/specs/header-auth-state.spec.js`.

- [x] [B065] (P1) Make lifecycle targets safe to inspect with Make dry-run mode.
  ### Summary
  The aggregate gateway workflow verifier uses Make's no-execute mode to inspect app-owned release, publish, and deploy recipes without activating them, but LoopAware rejects that standard planning mode before emitting its lifecycle plan.
  ### Deliverables
  - Accept Make's `-n`/`--dry-run` planning mode for lifecycle targets.
  - Continue rejecting ignore-errors, touch, and question modes.
  - Prove release, publish, and deploy planning succeeds without executing lifecycle scripts.

  ### Resolution
  Lifecycle targets now accept Make's standard no-execute modes while continuing to reject ignore-errors, touch, and question modes. The black-box lifecycle contract proves `make -n release`, `make -n publish`, and `make -n deploy` emit the canonical scripts without executing them. `make lifecycle-orchestration-contract-check`, `make release-workflow-check`, each exact dry-run target, and the complete `make ci` passed; the full gate included all release contracts, Go race coverage, the real containerized stack, and 456 browser scenarios in 3.6 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `CHANGELOG.md`, `Makefile`, `scripts/test-lifecycle-orchestration.sh`, and `scripts/validate-release-workflow.mjs`.

- [x] [B066] (P1) Measure deployable Linux memory instead of unused pages.
  ### Summary
  Production preflight rejected `tutosh` because Ansible reported 447 MiB of completely unused memory, even though Linux reported 3,808 MiB available to start a deployment without swapping. The preflight must measure deployable capacity rather than requiring the page cache to be empty.

  ### Deliverables
  - Read the canonical Linux `/proc/meminfo` `MemAvailable` value and require at least 512 MiB.
  - Fail closed when `MemAvailable` is absent or malformed; do not fall back to `MemFree`.
  - Keep the architecture and memory assertions distinct and report the detected capacity on failure.
  - Cover the app-owned preflight contract without invoking a production deployment.

  ### Resolution
  Replaced Ansible's `ansible_memfree_mb` assertion with a fail-closed parser for the Linux `MemAvailable` contract, kept architecture validation separate, and made low-capacity failures report the detected available MiB. A read-only host probe confirmed the rejected gateway had 447 MiB `MemFree` but 3,808 MiB `MemAvailable`, so no cache purge or gateway resize was warranted. The regression first failed with `deploy_preflight_must_measure_linux_available_memory`; `make release-workflow-check`, the pinned Ansible 2.19.8 production-playbook syntax check, and final `make ci` then passed, including Go race detection and all 457 browser scenarios in 4.3 minutes. No production deployment was attempted.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `.mprlab/deploy/ansible/tasks/preflight.yml`, `README.md`, and `scripts/validate-release-workflow.mjs`.

- [x] [B067] (P1) Verify the app-owned TAuth tenant contract without obsolete dotenv metadata.
  ### Summary
  Production preflight fails before deployment because the dependency verifier still requires `TAUTH_TENANT_ID_LOOPAWARE` and `TAUTH_SESSION_COOKIE_NAME_LOOPAWARE` in the shared TAuth dotenv. The app-owned `tauth_tenant` resource now owns those stable values, and the active gateway environment intentionally contains only the LoopAware signing secret.

  ### Deliverables
  - Read the LoopAware tenant ID and session cookie name from LoopAware's canonical environment while retaining the shared signing-key identity check.
  - Reject missing canonical LoopAware metadata and dependency secret mismatches without restoring obsolete shared TAuth dotenv keys.
  - Surface the verifier's sanitized failure reason from Ansible while keeping all dependency environment documents censored.
  - Cover the public dependency-verifier CLI and app-owned preflight contract without invoking a production deployment.

  ### Resolution
  Removed the verifier's obsolete reads of shared TAuth tenant ID and cookie metadata. The verifier now requires those stable values from LoopAware's canonical environment, continues to compare the LoopAware signing key with TAuth's active tenant signing key, and uses the canonical LoopAware values for the authenticated TAuth canary. The protected Ansible command records a non-fatal result under `no_log`, then a separate assertion reports only the verifier's sanitized stderr when the contract fails. Added black-box CLI coverage for the canonical environment shape, secret mismatch redaction, and missing app-owned metadata.

  The regression first failed with `tauth: missing required TAUTH_TENANT_ID_LOOPAWARE`. The focused dependency contract, aggregate release workflow contract, Python and shell syntax checks, Git diff check, and pinned Ansible 2.19.8 production-playbook syntax check passed. A live read-only invocation against the active LoopAware, TAuth, and Pinguin environments passed both authenticated canaries. Baseline `make ci` passed all 457 browser scenarios in 4.1 minutes, and final `make ci` passed all release and deployment contracts, Go race checks, and all 457 browser scenarios in 4.3 minutes. No production deployment or publication was attempted.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `.mprlab/deploy/ansible/tasks/preflight.yml`, `Makefile`, `scripts/test-loopaware-dependency-contract.sh`, `scripts/validate-release-workflow.mjs`, and `scripts/verify-loopaware-dependency-contract.py`.

- [x] [B068] (P0) Restore the production login control after mpr-ui config rejection.
  Goal:
  Restore the visible Google login control on the production landing page by bringing LoopAware's browser auth configuration onto the current shared `mpr-ui` contract.

  Requirements:
  Remove the retired `authButton` key from every environment, declare the canonical `/auth/session` path in each environment's auth config, and keep login presentation owned by the existing static `mpr-header` markup. Add no compatibility path or app-owned Google authentication scaffolding.

  Deliverables:
  - Update the served browser auth configuration and its external-asset test fixture.
  - Add black-box coverage that the served config applies the current session boundary, produces one visible header login control, and emits no orchestration error.
  - Verify the focused browser path and final repository CI gate.

  Validation:
  Reproduce the current production `config-ui.yaml does not allow authButton` console error, run the focused login browser scenarios, and run final `make ci` without deploying production.

  Resolution:
  Removed the retired `authButton` presentation object from both served browser environments and declared `/auth/session` as their canonical TAuth session boundary. Preserved the existing static `mpr-header sign-in-label="Login"` presentation owner, updated the CDN asset fixture to the current schema, and added a black-box browser regression that inspects the served YAML, verifies the applied session attribute and single visible header Google control, and rejects `mpr-ui-config` orchestration errors.

  Validation Results:
  Live read-only inspection reproduced the production `config-ui.yaml does not allow authButton` failure and confirmed the static header presentation was already present. `make lint-js` passed. `make test-integration` passed all 458 browser/API scenarios in 4.3 minutes. Final `make ci` passed config audit, builds, release and deployment contracts, JavaScript type checks, Go tests with race detection, and all 458 browser/API scenarios in 4.4 minutes. No release, publication, or production deployment was run.

  Review follow-up 2026-07-31:
  Made config audit fail closed when production environment inputs are absent and gave each production Compose service an explicit tracked `x-config-audit-env-file`; documentation-only `.env.*.example` and `.sample` paths are rejected. Removed the hard-coded test YAML parser so the browser regression now loads LoopAware's configured CDN parser and applies the actual served `/config-ui.yaml`. Aligned README environment guidance with those runtime and audit boundaries. `make config-audit`, `make lint-js`, and `make test-unit` passed; a clean archived copy with no private environment files passed config audit without warnings; final `make ci` passed all build, release, deployment-contract, type, Go race, and 458 browser/API scenarios in 4.5 minutes. No release, publication, or production deployment was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `.mprlab/deploy/docker-compose.yml`, `README.md`, `cmd/configaudit/main.go`, `cmd/configaudit/main_additional_test.go`, `cmd/configaudit/main_test.go`, `docker-compose.yml`, `docker-compose.computercat.yml`, `web/config-ui.yaml`, `tests/helpers/externalAssets.js`, and `tests/specs/header-auth-state.spec.js`.

- [x] [B069] (P0) Require signed tokens for public subscription state changes.
  Goal:
  Prevent unauthenticated callers from discovering or changing subscription state with only a site ID and email address.

  Requirements:
  - Keep public subscription creation and signed confirmation/unsubscribe email links.
  - Delete the tokenless status, confirmation, and unsubscribe contracts without aliases, compatibility responses, or origin-based authorization.
  - Preserve authenticated operator subscription management.

  Deliverables:
  - Remove the obsolete routes, handlers, payload types, helpers, and public documentation.
  - Add black-box API coverage that obsolete routes do not exist and signed link mutations still enforce valid tokens.

  Validation:
  - Run the focused public API integration suite and final `make ci`.

  Resolution:
  Deleted the public tokenless status, confirmation, and unsubscribe routes together with their handlers, payload types, helpers, tests, and API documentation. Subscription creation remains origin-bound, authenticated operators retain subscriber management, and recipient state changes now exist only behind signed confirmation and unsubscribe link tokens. Added black-box API coverage proving all three obsolete routes return 404 while valid, missing, invalid, already-used, confirmation, and unsubscribe token paths retain their current behavior.

  Validation Results:
  `make test-unit` passed. `make lint-js` passed. `make test-integration-api` passed all 122 API scenarios. The completion audit found and removed stale tokenless endpoint references from the tracked architecture and design documents. The exact final `make ci` passed configuration, browser, container, and workflow audits; vulnerability scans; builds; lint and type checks; Go tests and race tests; and all 452 browser/API scenarios in 4.4 minutes. The test-owned Compose projects cleaned up on exit; no production lifecycle action was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `README.md`, `docs/LA-100-email-subscriptions.md`, `docs/LA-116-split-frontend-backend.md`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/public.go`, `internal/api/public_handlers_additional_test.go`, `internal/api/public_subscription_errors_test.go`, `internal/api/public_test.go`, `tests/helpers/api.js`, and `tests/specs/api-public.spec.js`.

- [x] [B070] (P0) Prevent stored script execution in traffic path rendering.
  Goal:
  Render attacker-controlled visit paths as inert text on the authenticated traffic test page.

  Requirements:
  - Build traffic table rows with safe DOM APIs and text nodes; do not use HTML interpolation for stored visit fields.
  - Preserve the existing traffic data and display contract.

  Deliverables:
  - Replace the vulnerable row renderer.
  - Add a browser regression that records a poisoned path through the public collector, opens the authenticated page, and proves the payload renders as text without executing or creating attacker markup.

  Validation:
  - Run the focused traffic browser coverage and final `make ci`.

  Resolution:
  Replaced the authenticated traffic utility's stored-path HTML interpolation with explicit table-row and table-cell construction that assigns the path through `textContent`. Added a black-box browser regression that submits an image-event payload through the public visit collector, opens the authenticated traffic utility, and proves the exact payload remains visible as text without creating an image element or executing its handler.

  Validation Results:
  The focused Playwright scenario passed. Final `make ci` passed config audit, builds, release/deployment contracts, type checks, Go race checks, and all 448 browser/API scenarios in 4.4 minutes. The first focused harness invocation used a dashboard-only authentication wait on the standalone utility page; the corrected fixture uses the utility page's existing session-cookie contract. The test-owned Compose project was removed, and no production lifecycle action was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `web/app/traffic-test/index.html`, and `tests/specs/traffic-test-page.spec.js`.

- [x] [B071] (P0) Remove known vulnerable dependencies and unsupported container bases.
  Goal:
  Make shipped Go, JavaScript, mobile, and container artifacts use current supported dependency contracts with repeatable vulnerability checks.

  Requirements:
  - Upgrade reachable vulnerable Go modules and vulnerable production npm dependency paths.
  - Move build and runtime images to supported, immutable bases while preserving multi-architecture builds.
  - Add repository-native audit gates that fail on actionable vulnerabilities without introducing compatibility shims.

  Deliverables:
  - Updated manifests, lockfiles, Dockerfile bases, Make targets, and CI coverage.
  - Documented audit commands and zero-actionable-finding results for shipped artifacts.

  Validation:
  - Run Go vulnerability analysis, production npm audits, image inspection, the focused build gates, and final `make ci`.

  Resolution:
  Upgraded the four reachable vulnerable Go module families to current fixed releases, advanced Expo SDK 56 packages and the pinned EAS CLI to their supported patch contracts, and replaced vulnerable production and EAS-tool transitive npm paths with exact secure versions. Replaced the end-of-life Alpine 3.20 runtime and floating Go builder with supported Go 1.26.5/Alpine 3.24 multi-architecture manifest-list digests. Added a pinned `govulncheck` plus full npm audit and immutable container-base contract to `make security-audit` and `make ci`. Updated `tidy-check` to Go 1.26's non-mutating `go mod tidy -diff` so intentional module upgrades can pass while actual tidy drift still fails.

  Validation Results:
  Expo's dependency compatibility check reported all packages current. A clean `npm ci`, all three full npm audits, mobile configuration/API-boundary/type checks, and EAS CLI 21.5.0 startup passed with zero npm vulnerabilities. `govulncheck` reported zero affected symbols and zero vulnerable imported packages; its verbose module-only notice is the unfixed, unimported `x/crypto/openpgp` package. The pinned manifests resolved for amd64 and arm64, `docker build --pull` succeeded, and Docker Scout reported 0 critical, 0 high, 0 medium, and 0 low findings across the 64-package runtime image. Final `make ci` passed the new security gate, config audit, builds, release/deployment contracts, type checks, Go race checks, and all 448 browser/API scenarios in 4.3 minutes. The audit-only image and test-owned Compose project were removed; no production lifecycle action was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Dockerfile`, `Makefile`, `README.md`, `go.mod`, `go.sum`, `mobile/eas.json`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/scripts/validate-mobile-config.mjs`, and `scripts/audit-container-bases.sh`.

- [x] [B072] (P0) Enforce least-privilege GitHub repository controls.
  Goal:
  Protect production branches and automation from mutable actions, writable default tokens, unreviewed changes, and disabled security scanning.

  Requirements:
  - Pin workflow actions to immutable commits and declare least-privilege workflow permissions.
  - Protect `master` and the gateway-owned Pages branch without breaking the declared publication owner.
  - Restrict Actions and enable supported dependency, secret, and code scanning controls.

  Deliverables:
  - Hardened workflow source plus verified repository, branch, and scanning settings.
  - Black-box/static workflow contract coverage for immutable action references and required paths.

  Validation:
  - Validate workflow syntax and policy checks, query the applied GitHub settings, and run final `make ci`.

  Resolution:
  Pinned every CI action to its resolved 40-character GitHub commit, limited the workflow token to `contents: read`, added the Dockerfile and all GitHub control files to both event filters, and added weekly grouped Dependabot coverage for Go, Docker, Actions, and all three npm roots. Added tracked static workflow and authenticated live-repository audit commands. Restricted live Actions execution to full-SHA GitHub-owned actions, made default workflow tokens read-only and unable to approve pull requests, enabled Dependabot security updates, secret scanning, push protection, and extended CodeQL default setup. Protected `master` with the current `test` status, one stale-dismissing last-push-independent approval, linear history, resolved conversations, and no force pushes or deletion. Protected `gh-pages` from deletion while retaining the exact gateway-required force-with-lease activation contract.

  Validation Results:
  Workflow and Dependabot YAML parsing plus the static workflow policy gate passed. `make github-security-audit` verified all applied Actions, scanning, branch, and Pages settings. CodeQL setup run 30874488083 completed successfully for Actions, Go, JavaScript/TypeScript, and Python. Dependabot and secret scanning reported zero open alerts; CodeQL exposed 13 existing source findings that are tracked separately as B078 instead of being silently dismissed. Final `make ci` passed the new workflow policy check, vulnerability gates, config audit, builds, release/deployment contracts, type checks, Go race checks, and all 448 browser/API scenarios in 4.2 minutes. GitHub did not enable the optional non-provider secret patterns or validity checks for this public personal-account repository; the supported provider scanning and push-protection controls are enabled. No release, publication, or production deployment was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `.github/workflows/ci.yml`, `.github/dependabot.yml`, `Makefile`, `README.md`, `scripts/audit-github-workflow.py`, and `scripts/audit-github-repository.sh`; live GitHub repository settings were also updated.

- [x] [B073] (P1) Pin browser dependencies and enforce a static-hosting CSP.
  Goal:
  Make browser dependency delivery reproducible and constrain executable content on the GitHub Pages frontend.

  Requirements:
  - Replace mutable CDN selectors with one canonical immutable mpr-ui release and integrity-checked third-party assets.
  - Add a static-hosting-compatible CSP to every HTML entry point while preserving mpr-ui and TAuth ownership of authentication.
  - Keep third-party browser dependencies on the approved CDN path; do not vendor them or create app-owned auth scaffolding.

  Deliverables:
  - Pinned asset declarations, CSP policy, local proxy alignment, documentation, and automated drift guards.

  Validation:
  - Run browser auth, security-header, and static dependency policy scenarios plus final `make ci`.

  Resolution:
  Pinned mpr-ui v3.11.5 to its full release commit and added verified SHA-384 integrity to every directly fetched jsDelivr dependency, including the supported js-yaml 4.3.0 release. Added one canonical static CSP source, placed the matching policy before active content in all 49 HTML entry points, and aligned local, test, and ComputerCat proxy headers with the same policy plus edge-only `frame-ancestors 'none'`. Preserved mpr-ui/TAuth authentication ownership and the approved CDN-only dependency path. Added a static drift audit and a focused browser-security Make target; served-document assertions now verify pinned declarations without depending on third-party network timing.

  Validation Results:
  Re-fetched all four pinned assets and independently verified their SHA-384 digests. `make browser-security-audit` confirmed 49 protected HTML entry points, 44 immutable mpr-ui declarations, and three aligned proxy policies. `make lint-js` passed. The focused proxy/browser gate passed all 81 authentication, immutable-asset, CSP, and security-header scenarios in 59.7 seconds. Final `make ci` passed vulnerability scans, dependency audits, build, lint, type checks, Go tests, race tests, and all 448 browser/API scenarios in 4.0 minutes. No publication, release, or production deployment was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `configs/content-security-policy.txt`, `docker-compose.yml`, `docker-compose.computercat.yml`, `tests/docker-compose.yml`, `tests/package.json`, `tests/helpers/externalAssets.js`, `tests/specs/header-auth-state.spec.js`, `tests/specs/security-headers.spec.js`, `scripts/audit-browser-assets.py`, and every `web/**/*.html` entry point.

- [x] [B074] (P1) Define trusted proxy and edge metadata boundaries.
  Goal:
  Ensure client identity, rate limiting, and location analytics cannot be influenced by untrusted forwarding or edge-geo headers.

  Requirements:
  - Require and validate the canonical trusted proxy CIDR configuration at startup.
  - Configure Gin's proxy trust explicitly and accept forwarded client metadata only across that boundary.
  - Reject or strip caller-supplied edge location metadata unless an owned proxy supplies the canonical value.

  Deliverables:
  - Typed runtime config, proxy middleware, deployment/local configuration, documentation, and black-box spoofing regressions.

  Validation:
  - Prove direct and proxied client-IP behavior, rate-limit resistance to spoofed headers, geo-header rejection, and final `make ci`.

  Resolution:
  Added a required typed proxy contract that accepts only canonical non-catch-all CIDRs, rejects duplicates, and requires every edge-geo proxy to be a subset of the general proxy boundary. The server now configures Gin's trusted proxies explicitly, uses only the owned `X-Forwarded-For` chain for client identity, and removes forwarding headers from direct or otherwise untrusted peers before HTTPS detection, logging, storage, and rate limiting. Edge location headers are independently stripped unless the immediate peer is in the explicit edge-geo boundary; every tracked environment keeps that boundary empty, so caller-supplied Cloudflare, Vercel, and CloudFront metadata is rejected. Local, test, and ComputerCat Compose stacks assign gHTTP a fixed address and trust only that address; the production resource declaration trusts the gateway-owned internal network. Public feedback, mobile feedback, subscriptions, and browser error limits are scoped by operation, site, and verified client IP so one site's traffic does not consume another site's window.

  Validation Results:
  Config-loading regressions proved missing, non-canonical, duplicate, catch-all, and out-of-bound edge proxy declarations fail closed. Middleware HTTP regressions proved direct spoof headers are removed and configured proxy metadata is accepted. The focused proxy stack passed five API cases and the dashboard geo-fallback case; its feedback, subscription, and browser-error tests rotated spoofed client headers on every request and still reached `429`. The exact final `make ci` passed config and browser policy audits, vulnerability scans, dependency audits, builds, lint and type checks, Go tests and race tests, and all 448 browser/API scenarios in 4.3 minutes. No release, publication, or production deployment was run.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `.mprlab/deploy/resources.yml`, `Makefile`, `README.md`, `cmd/configaudit/main_test.go`, `cmd/server/main.go`, `cmd/server/main_test.go`, `configs/.env.loopaware.example`, `configs/.env.loopaware.computercat.example`, `configs/config.loopaware.yml`, `docker-compose.yml`, `docker-compose.computercat.yml`, `internal/api/middleware.go`, `internal/api/middleware_test.go`, `internal/api/public.go`, `internal/api/public_helpers_test.go`, `internal/api/public_test.go`, `internal/api/sentry.go`, `internal/api/visit_collector_additional_test.go`, `internal/serverconfig/config.go`, `tests/configs/config.loopaware.yml`, `tests/configs/loopaware.env`, `tests/docker-compose.yml`, `tests/package.json`, `tests/specs/api-admin.spec.js`, `tests/specs/api-la-sentry.spec.js`, `tests/specs/api-public.spec.js`, and `tests/specs/dashboard-traffic.spec.js`.

- [x] [B075] (P1) Neutralize spreadsheet formulas in subscriber CSV exports.
  Goal:
  Prevent exported subscriber-controlled fields from executing as spreadsheet formulas.

  Requirements:
  - Apply the existing CSV cell neutralization contract to every subscriber-controlled string field.
  - Preserve CSV structure, Unicode data, and ordinary email/name values.

  Deliverables:
  - Hardened authenticated subscriber export and black-box formula-payload coverage.

  Validation:
  - Create malicious subscriber values through the public API, export them through the authenticated API, and run final `make ci`.

  Resolution:
  Applied the existing spreadsheet-formula neutralization contract to every string column in authenticated subscriber CSV exports. The black-box API flow now creates subscribers whose names begin with `=`, `+`, `-`, and `@`, plus an ordinary quoted Unicode name, then verifies that export prefixes formula-bearing cells while preserving email values, Unicode, and CSV quoting.

  Validation Results:
  `make test-unit`, `make lint-js`, and `make test-integration-api` passed; the focused API stack ran 122 scenarios including public subscriber creation and authenticated CSV export. The exact final `make ci` passed configuration and browser policy audits, vulnerability and dependency scans, builds, lint and type checks, Go tests and race tests, and all 448 browser/API integration scenarios in 4.4 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `internal/api/admin.go`, and `tests/specs/api-admin.spec.js`.

- [x] [B076] (P1) Bound HTTP request resources and public visit ingestion.
  Goal:
  Prevent oversized or slow requests and unbounded public visit bursts from consuming server resources.

  Requirements:
  - Enforce route-appropriate body limits at the HTTP edge with a stable 413 response.
  - Configure read and idle server timeouts and a bounded header size without breaking server-sent events.
  - Add a dedicated public visit ingestion limit that preserves normal tracking traffic.

  Deliverables:
  - Central request-limit middleware, server resource settings, visit limiter, documentation, and black-box limit coverage.

  Validation:
  - Exercise oversized, slow-boundary, SSE, and visit-burst behavior through public HTTP routes and run final `make ci`.

  Resolution:
  Added a central route-aware body boundary that reads request content before dispatch, permits 64 KiB for standard mutations and 1 MiB for protected LA Sentry ingestion, rejects bodies on pixel visits and bodyless methods, and returns the stable `413 request_too_large` response for oversized content. The HTTP server now bounds header reads, complete request reads, idle connections, and header bytes while explicitly retaining a zero write timeout for server-sent events. Public visits use a separate bounded 120-request/30-second window per site and verified client address with bounded counter storage.

  Validation Results:
  Server-construction coverage verified the read, idle, header, and zero-write-timeout contract. The black-box API stack used a random loopback-only backend port to prove an incomplete body is cut off at the 10-second read boundary while authenticated SSE remains available, oversized JSON returns `413`, and the 120th visit succeeds while the 121st returns `429` despite rotating spoofed forwarding headers. `make test-unit`, `make lint`, and `make test-integration-api` passed. The exact final `make ci` passed configuration and browser policy audits, vulnerability and dependency scans, builds, lint and type checks, Go tests and race tests, and all 451 browser/API scenarios in 4.5 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `cmd/server/main.go`, `cmd/server/main_test.go`, `internal/api/middleware.go`, `internal/api/public.go`, `internal/api/visit_collector.go`, `tests/docker-compose.yml`, `tests/helpers/config.js`, `tests/scripts/run-integration.sh`, and `tests/specs/api-public.spec.js`.

- [x] [B077] (P1) Enforce private modes for local secret inputs.
  Goal:
  Prevent local dotenv and private-key inputs from being group- or world-readable.

  Requirements:
  - Fail configuration audit when an existing private input is not mode `0600`.
  - Repair current ignored local secret/key modes without reading or exposing their contents.
  - Keep absent local inputs compatible with the tracked audit-fixture contract.

  Deliverables:
  - Config-audit enforcement, CLI-level regression coverage, corrected local modes, and documentation alignment.

  Validation:
  - Exercise secure, insecure, and absent inputs through the public config-audit command and run final `make ci`.

  Resolution:
  Extended `config-audit` to collect actual Compose env files, repo-root and canonical `configs/` dotenv inputs, `.mprlab/deploy/.env`, and explicitly mounted private-key files, then require every existing private input to be a non-symlink regular mode-`0600` file. Documentation examples and tracked audit fixtures remain outside the private runtime-input set, and missing runtime env/key files remain valid for source-only audits. The ComputerCat Compose contract now mounts only the exact certificate and private-key files instead of the containing certificate directory. Without reading their contents, narrowed `configs/.env.ghttp` and the four ignored `configs/.env.*.integration` files from `0644` to `0600`; all other discovered local private inputs were already `0600`, and the documented external ComputerCat key was absent.

  Validation Results:
  CLI-level regressions exercised absent runtime inputs with a tracked audit fixture, secure dotenv/key/deployment inputs, separate insecure dotenv, private-key, and deployment modes, and rejection of a mode-`0600` symlink to a regular private-key target. `make config-audit` and `make test-unit` passed. The exact final `make ci` passed the enforced mode audit, browser and workflow policy audits, vulnerability and dependency scans, builds, lint and type checks, Go tests and race tests, and all 452 browser/API scenarios in 4.4 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `cmd/configaudit/main.go`, `cmd/configaudit/main_test.go`, and `docker-compose.computercat.yml`; local permission-only changes were applied to five ignored `configs/.env.*` files.

- [x] [B078] (P0) Resolve the CodeQL security findings exposed by default setup.
  Goal:
  Eliminate actionable CodeQL security paths and leave every non-production or tool-only detection with an evidence-backed disposition.

  Requirements:
  - Replace any attacker-influenced DOM-to-HTML reinterpretation and polynomial regular-expression paths with bounded, text-safe contracts.
  - Remove exploitable filesystem race or log-injection behavior without weakening existing functionality.
  - Treat test-fixture detections as findings until source and runtime evidence prove they are non-production false positives; dismiss only with a specific recorded justification.
  - Keep the immutable workflow-permissions fix that addresses the remote master alert already corrected by B072.

  Deliverables:
  - Production fixes, focused black-box regressions, explicit false-positive dispositions, and a zero-unreviewed-alert CodeQL result after the corrected source reaches GitHub.

  Validation:
  - Run focused browser/client/tool coverage, local CodeQL analysis when available, inspect the resulting GitHub alerts without exposing secrets, and run final `make ci`.

  Implementation Status (2026-08-03):
  Replaced the DOM-configured unauthorized redirect with the canonical `/login` path and removed the obsolete redirect field, replaced both React Native slash-trimming expressions with a length-bounded linear scan, replaced test fixture `Math.random` identifiers with `crypto.randomBytes`, and changed the iOS project patcher to open one no-follow file descriptor for validation, reading, writing, truncation, and sync. Request logging now removes carriage returns and line feeds, repairs invalid UTF-8, and caps every request-derived field before structured logging. The test harness now accepts only HTTP(S) loopback frontend and backend origins.

  Validation Results:
  Focused React Native package, mobile tool, Go HTTP, and browser-security gates passed, including a poisoned dashboard redirect, bounded request-log values, iOS patcher idempotence, and symlink rejection. The exact GitHub analyzer version, CodeQL 2.26.2 with the security-extended suites, reported zero Go findings and zero Actions findings. JavaScript reported only two paths in which the non-secret `TAUTH_SESSION_COOKIE_NAME` test fixture is placed into a Cookie header sent to the runner-owned loopback stack; GitHub alerts 9 and 10 were dismissed as false positives with that specific runtime justification. The remaining 11 live alerts still describe the old `10ad3f511c49c6dedebb03ed3514e754e03e2c69` master source and must close through a default-setup rerun after the corrected source reaches GitHub. No commit or push was performed without operator authorization.

  Follow-up (2026-08-04):
  Removed the direct file-derived Cookie request header from the slow-body/SSE regression instead of retaining its false-positive disposition. The regression now installs the signed test session as Playwright browser state and verifies the SSE response through a same-origin browser fetch, preserving the authenticated resource-boundary contract without an explicit outbound header data flow.

  Final `make ci` passed the configuration, browser, container, and workflow audits; Go and npm vulnerability scans; builds; lint and type checks; Go tests and race tests; and all 452 browser/API scenarios in 4.4 minutes. The authenticated live-repository audit also reconfirmed least-privilege Actions, extended CodeQL default setup, protected production branches, zero open Dependabot alerts, and zero open secret-scanning alerts. The integration project shut down cleanly, and no release, publication, or production deployment was run.

  PR Chain Recovery (2026-08-05):
  PR #305 was incorrectly opened against `master` even though its B079 branch descended from B078, then squash-merged as `96b3f2a`. The merged `master` tree exactly matches the B079 branch tip, and B078 is an ancestor of that tip, proving the complete B078 implementation reached the default branch. The default-branch CodeQL rerun passed with zero open code-scanning alerts; Dependabot and secret scanning also report zero open alerts. Merged current `master` forward into the B078 branch so PR #304 retains only this completion record instead of conflicting with the already merged implementation. The exact pre-recovery `master` tree also passed local `make ci`, including all 456 browser/API scenarios.

  Hosted Stack Validation Follow-up (2026-08-05):
  The repaired dependency stack exposed a browser-test isolation gap on every hosted branch: the four-hour auth scenario completed its Google/TAuth exchange and rendered the authenticated dashboard, but its console-clean assertion also captured connection resets from three unrelated page-view requests to the production LoopAware analytics endpoint. The shared external-asset fixture now fulfills only that exact production `/public/visits` pixel boundary with a transparent GIF, keeping the auth regression strict while preventing tests from writing to or depending on production analytics. `make lint-js` and the focused 100-scenario browser-security gate passed, including the previously failing stale-idle login scenario. The exact final `make ci` then passed every audit, vulnerability scan, build, lint/type check, Go test and race test, plus all 456 browser/API scenarios in 4.4 minutes.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `clients/react-native/src/index.tsx`, `internal/api/middleware.go`, `internal/api/middleware_test.go`, `mobile/scripts/fix-ios-project-warnings.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `tests/README.md`, `tests/helpers/config.js`, `tests/helpers/externalAssets.js`, `tests/helpers/fixtures.js`, `tests/specs/api-public.spec.js`, `tests/specs/header-auth-state.spec.js`, and `web/app/index.html`; GitHub alerts 9 and 10 also received evidence-specific false-positive dispositions before the direct test request-header flow was removed.

- [x] [B079] (P1) Restore authenticated landing redirects and permit trusted browser asset connections.
  Goal:
  Make authenticated landing states resolve to the dashboard and eliminate CSP violations caused by trusted immutable browser assets.

  Requirements:
  - Redirect authenticated `/` and `/login` visits to `/app`, including silent session restoration, so landing content cannot remain paired with an authenticated header.
  - Preserve the visible Google sign-in control for anonymous sessions and retain mpr-ui ownership of Google authentication.
  - Keep authenticated resource, pricing, policy, and subscription pages on their current public-page contract unless the user starts a login flow.
  - Allow browser connections to the already trusted jsDelivr asset origin without widening the policy to unrelated origins.
  - Keep every HTML meta policy and proxy response-header policy aligned with the canonical CSP.

  Deliverables:
  - Authenticated landing redirects, canonical CSP alignment, black-box session-restoration coverage, and browser-boundary verification.

  Validation:
  - Run the browser asset/security gates, authenticated landing regression, final `make ci`, and a Chrome reload against the owned local stack.

  Resolution (2026-08-04):
  Restored the header-auth state machine so authoritative authenticated snapshots on `/` and `/login` navigate to `/app`, including silent session restoration, while anonymous root sessions retain the mpr-ui-owned Google sign-in control and supported authenticated public pages remain in place. Removed the persisted explicit-logout override that could downgrade a newly restored authenticated session after navigation. Added jsDelivr only to the canonical `connect-src` allowlist and propagated the aligned policy to every HTML entry point and proxy configuration.

  Hosted CI Follow-up (2026-08-04):
  The first hosted correction run passed CodeQL and 455 of 456 full integration scenarios, then exposed one same-document transition gap: an authenticated DOM snapshot could clear the in-memory logout-pending overlay immediately after mpr-ui emitted its server-confirmed logout event. The follow-up keeps that transient state for the lifetime of the current document while leaving the removed cross-navigation persistence deleted, so a newly loaded authenticated document still redirects to `/app`. The focused browser-security target now includes the logout-hardening scenarios that exposed this boundary.

  Validation Results:
  The clean pre-change `make ci` baseline passed all 452 browser/API scenarios. The initial corrected focused `make test-integration-browser-security` gate passed all 86 scenarios, including anonymous Google sign-in, normal and silent authenticated root redirects, and the jsDelivr response-policy assertion; after the hosted logout-transition finding, the expanded focused gate passed all 100 auth, logout, CSP, and security-header scenarios. A cache-bypassing Chrome reload reached a hydrated `/app` with both auth layers authenticated, successful `/auth/session` and `/api/me` responses, and no CSP violation after the ignored local verifier input was aligned with the active TAuth tenant. After that browser session expired during hosted validation, the final cache-bypassing reload correctly remained on anonymous `/` with exactly one visible Google sign-in control and no fresh JavaScript or CSP errors. The local full gate passed every pre-integration audit, vulnerability scan, build, lint/type check, Go test, and race test; three unchanged 456-scenario integration attempts were terminated only by the binding 350-second outer watchdog after 400, 400, and 371 passing scenarios on a Docker host shared with unrelated active workloads. The first hosted full run passed 455 scenarios and exposed the corrected logout transition above. The follow-up commit `bdcedf6` passed all CodeQL analyzers and the canonical hosted `make ci`, including all 456 browser/API scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `configs/content-security-policy.txt`, `docker-compose.yml`, `docker-compose.computercat.yml`, `tests/docker-compose.yml`, `tests/helpers/fixtures.js`, `tests/package.json`, `tests/specs/header-auth-state.spec.js`, `tests/specs/logout-hardening.spec.js`, `tests/specs/security-headers.spec.js`, `web/header-auth.js`, `web/index.html`, `web/login/index.html`, and the other 47 `web/**/*.html` entry points whose CSP meta declaration mirrors the canonical policy.

- [x] [B080] (P0) Remove app-owned GitHub Pages domain metadata.
  Goal:
  Let the schema-v3 gateway remain the sole authority for LoopAware's GitHub
  Pages domain and generated release marker.

  Requirements:
  - Remove the committed `web/CNAME` file instead of adding a compatibility
    exception to release assembly.
  - Keep the manifest's `github_pages.domain` declaration as the only tracked
    Pages domain intent.
  - Reuse the real gateway release boundary as acceptance; do not add a
    duplicate fixture or unit-test matrix for one obsolete source file.

  Deliverables:
  - A Pages source tree without gateway-owned metadata and an exact releasable
    source commit.

  Validation:
  - Run `make release` once for the corrected commit, then publish, deploy, and
    retry that immutable release on the ordered disposable-host chain.

  Resolution (2026-08-06):
  Removed `web/CNAME`. The real gateway release accepted the Pages source,
  built the exact Pages artifact, and reached the independent mobile release
  boundary without any app-owned Pages metadata exception.

- [x] [B081] (P0) Build and publish native store artifacts locally.
  Goal:
  Make LoopAware release produce signed iOS and Android store artifacts on the
  operator machine without Expo Application Services.

  Requirements:
  - Keep Expo only as the application framework and local native-project
    generator; remove EAS CLI, `eas.json`, hosted builds, and hosted submits.
  - Build one signed IPA and one signed AAB from the exact sealed source and
    release timestamp.
  - Publish the sealed IPA directly to App Store Connect and the sealed AAB
    directly to Google Play using the repository-owned provider clients.
  - Treat the schema-v3 `mobile_application` resource as the authority for the
    four repository-owned build and publication commands.
  - Keep native build and store-publication acceptance inside LoopAware; it
    must not depend on a sibling gateway checkout or gateway test fixture.
  - Reuse one real build per platform as acceptance and do not add fixture or
    unit-test matrices for native publication.

  Deliverables:
  - Local mobile build and publication scripts, a local-artifact manifest
    declaration, and removal of every EAS deployment dependency.

  Validation:
  - Run the canonical CI once for the changed source commit.
  - Invoke the manifest-selected builders to produce one real signed AAB and
    IPA locally, then run the manifest-selected provider clients against those
    exact artifacts in Google Play and App Store Connect preflight mode.

  Resolution (2026-08-06):
  The exact manifest-selected builders produced a signed AAB and IPA directly
  from the LoopAware checkout. The AAB passed ZIP, JAR-signature, upload-key,
  and `bundletool` validation; Google Play verified live publisher authority.
  The IPA passed archive, export, ZIP, signing, and live App Store Connect app
  validation. This direct acceptance exposed and fixed the Android publisher's
  rejection of an artifact moved from its temporary assembly directory: the
  provider client now binds the selected artifact by filename, byte size,
  SHA-256 digest, release identity, package, and signing identity instead of
  requiring the obsolete absolute assembly path. No store artifact was
  uploaded during acceptance. Canonical `make ci` passed, including all 456
  real Docker-backed browser and API scenarios.

  Review Follow-up (2026-08-06):
  The Google Play client now requires both sealed build-manifest fingerprints
  to match the canonical upload key and requires ZIP, JAR-signature,
  release-signer, and `bundletool` validation before publisher preflight.
  Both native builders reject unknown options and remove their unique private
  workspaces after success or failure unless the operator explicitly retains
  the workspace. The mobile dependency override now uses patched `js-yaml`
  4.3.1. Focused boundary probes rejected unknown builder options and an
  Android manifest without sealed signer metadata before network access.
  Config validation, mobile typechecking, the dependency audit, and
  `make lint` passed. Canonical `make ci` also passed, including all 456 real
  Docker-backed browser and API scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `CHANGELOG.md`, `mobile/package.json`,
  `mobile/package-lock.json`, `mobile/scripts/build-android-bundle.mjs`,
  `mobile/scripts/build-ios-archive.mjs`,
  `mobile/scripts/publish-android-play.mjs`, and
  `mobile/scripts/validate-mobile-config.mjs`.

- [x] [B082] (P0) Restore release CI after the image-size advisories.
  Goal:
  Remove the vulnerable `image-size` parser from every LoopAware-owned release
  input so the canonical security gate can pass without an advisory exemption.

  Requirements:
  - Keep React and React Native as consumer-owned peer dependencies.
  - Align the committed lockfile with the existing `--legacy-peer-deps`
    installation and package-verification contract.
  - Remove the uninstalled Metro peer tree that carries the vulnerable
    `image-size` dependency from the React Native client release input.
  - Replace the mobile application's installed vulnerable package with a
    repository-owned patched fork until an upstream patched release exists.
  - Reject malformed ICNS and ISO base media boxes instead of allowing parser
    offsets to remain unchanged.
  - Preserve the security audit threshold and deployment lifecycle unchanged.

  Deliverables:
  - A canonical React Native client lockfile, patched mobile dependency, and
    executable regression audit for the published denial-of-service inputs.

  Validation:
  - Run both affected npm audits, the React Native client package check, the
    mobile check, and final `make ci`.

  Resolution (2026-08-08):
  Regenerated the React Native library lockfile with its existing
  `--legacy-peer-deps` install contract so consumer-owned React Native and Metro
  packages are no longer captured as release inputs. Replaced the mobile
  application's vulnerable `image-size` 1.2.1 package with the repository-owned
  `@loopaware/image-size` 1.2.2 fork, preserving Metro's callable CommonJS API
  while rejecting ICNS entries and ISO base media boxes whose lengths cannot
  advance the parser. Added a clean local-package installation contract and an
  executable audit that proves malformed ICNS and JPEG XL inputs terminate and
  are rejected.

  Validation Results:
  Both affected npm audits reported zero vulnerabilities. The React Native
  client typecheck, build, and packed-consumer verification passed. A clean
  mobile `npm ci`, the malformed-input security audit, mobile config and API
  boundary checks, and mobile TypeScript check passed. Final `make ci` passed,
  including Go build, vet, tests, race tests, and all 456 Docker-backed browser
  and API integration scenarios.

  Changed Files:
  `PLAN.md`, `.gitignore`, `.mprlab/ISSUES.md`, `Makefile`,
  `clients/react-native/package-lock.json`, `mobile/.npmrc`,
  `mobile/package.json`, `mobile/package-lock.json`,
  `mobile/scripts/audit-image-size-security.mjs`, and
  `mobile/vendor/image-size/**`.

- [x] [B083] (P0) Restore sealed React Native package installation.
  Goal:
  Make the release assembler install the intentionally peer-free React Native
  client lockfile without resolving consumer-owned React Native and Metro
  packages.

  Requirements:
  - Commit the npm peer-dependency policy used to generate the lockfile beside
    the React Native package manifest.
  - Make the local client install consume that source-owned policy instead of
    supplying a separate Makefile flag.
  - Preserve the generic gateway lifecycle, the peer dependency declarations,
    and the zero-vulnerability release input.

  Deliverables:
  - One package-local npm policy and a local install command aligned with the
    sealed release boundary.

  Validation:
  - Run the exact sealed npm install command, the React Native package check,
    both affected npm audits, and final `make ci`.

  Resolution (2026-08-09):
  Added the React Native package's canonical `legacy-peer-deps=true` npm policy
  beside its manifest and removed the duplicate Makefile flag. Local CI and
  the sealed release snapshot now consume the same package-owned policy while
  the generic gateway continues to omit consumer-owned peer packages.

  Validation Results:
  The exact release install command, React Native typecheck, build, packed
  consumer verification, and both affected npm audits passed with zero
  vulnerabilities. Final `make ci` passed all build, security, lint, Go test,
  race, and release contract gates plus all 456 Docker-backed browser and API
  integration scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, and
  `clients/react-native/.npmrc`.

- [x] [B084] (P0) Ship the vendored image-size runtime.
  Goal:
  Make clean checkouts install a complete repository-owned image-size package
  for Metro and the executable security audit.

  Requirements:
  - Track the vendored package's declared `dist/index.js` entry point and its
    complete runtime module graph.
  - Keep unrelated mobile build output ignored.
  - Preserve the patched ICNS and ISO base media rejection behavior.

  Deliverables:
  - A narrowly scoped ignore exception for the vendored runtime distribution.

  Validation:
  - Install mobile dependencies from Git-tracked inputs, run the image-size
    security audit and mobile check, and run final `make ci`.

  Resolution (2026-08-09):
  Narrowed the mobile ignore contract so the repository-owned image-size
  package includes its declared distribution and complete runtime module graph
  while all other mobile `dist` output remains ignored. A fresh installation
  from the staged Git index now loads the patched package without relying on
  stale local dependencies.

  Validation Results:
  A clean staged-index checkout installed all 482 mobile dependencies, ran the
  malformed ICNS and JPEG XL security probes, and passed mobile configuration,
  API-boundary, and TypeScript checks with zero npm vulnerabilities. Final
  `make ci` passed every build, audit, lint, Go test, race, and release contract
  gate plus all 456 Docker-backed browser and API integration scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, `mobile/.gitignore`, and
  `mobile/vendor/image-size/dist/**`.

- [x] [B085] (P0) Close the vendored TIFF descriptor race.
  Goal:
  Read TIFF metadata from one opened file identity so an attacker cannot swap
  the path between size inspection and byte access.

  Requirements:
  - Open the TIFF once and derive both size and bytes from that descriptor.
  - Close the descriptor after successful reads and every read failure.
  - Preserve the current TIFF parsing API and the existing ICNS and ISO base
    media security corrections.

  Deliverables:
  - A descriptor-owned TIFF read transaction and executable descriptor-lifetime
    regression coverage.

  Validation:
  - Run the image-size security audit, mobile check, and final `make ci`.

  Resolution (2026-08-09):
  Replaced the TIFF path-stat/open sequence with one descriptor-owned
  open, fstat, read, and finally-close transaction. Extended the executable
  image-size security audit to reject path inspection after open and to prove
  every descriptor closes after both a successful TIFF parse and an injected
  TIFF read failure.

  Validation Results:
  A fresh mobile dependency install passed with zero npm vulnerabilities. The
  expanded image-size security audit, mobile configuration, API-boundary, and
  TypeScript checks passed. Final `make ci` passed every build, audit, lint, Go
  test, race, and release contract gate plus all 456 Docker-backed browser and
  API integration scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`,
  `mobile/scripts/audit-image-size-security.mjs`, and
  `mobile/vendor/image-size/dist/types/tiff.js`.

- [x] [B086] (P1) Make the unauthenticated dashboard redirect assertion deterministic.
  Goal:
  Keep the poisoned landing-path browser scenario synchronized with the
  observable login destination across chained browser navigations.

  Requirements:
  - Assert the final login URL through the established retrying browser
    assertion instead of subscribing after the initial dashboard commit.
  - Preserve the poisoned DOM configuration and unauthorized API probes.
  - Preserve the assertion that the executable landing payload never runs.

  Deliverables:
  - A deterministic public-browser assertion for the dashboard-to-login
    redirect.

  Validation:
  - Run the focused browser-security integration target and final `make ci`.

  Resolution (2026-08-09):
  Replaced the post-commit navigation subscription with the suite's retrying
  URL assertion so the scenario observes the final login destination across
  the dashboard redirect without racing the intermediate browser commit.

  Validation Results:
  The focused browser-security target passed all 100 scenarios. Final
  `make ci` passed every build, audit, lint, Go test, race, and release contract
  gate plus all 456 Docker-backed browser and API integration scenarios.

  Changed Files:
  `PLAN.md`, `.mprlab/ISSUES.md`, and
  `tests/specs/header-auth-state.spec.js`.

- [x] [B087] (P0) Use the current production site identifier.
  Goal:
  Send LoopAware traffic and feedback data to the current production site.

  Requirements:
  - Replace the retired production site identifier in the runtime configuration.
  - Replace the retired production site identifier in each core public page.
  - Keep the documented example site identifier unchanged.

  Deliverables:
  - One current production site identifier for LoopAware browser integrations.

  Validation:
  - Verify the current identifier in the runtime configuration and core pages.
  - Run final `make ci`.

  Resolution (2026-08-28):
  Replaced the retired site identifier with the current production identifier
  in the runtime configuration and the six core page traffic scripts. Kept the
  documented example identifier unchanged.

  Validation Results:
  The configuration audit passed. Final `make ci` passed all build, audit,
  lint, Go test, race, and release contract gates and all 457 browser and API
  integration scenarios.

  Changed Files:
  `.mprlab/ISSUES.md`, `web/config.yml`, `web/index.html`,
  `web/login/index.html`, `web/pricing/index.html`, `web/privacy/index.html`,
  `web/terms/index.html`, and `web/app/index.html`.

## Improvements

- [x] [I082] (P1) {I081} Replace the text lists below the web location map with a Locations table.
  Evidence: Below the web location map, the Locations panel prints three text lists: Locations by area, for example `California, United States · 5 unique visitors · 841 page views · IP estimate: 841 page views`, Countries without map outlines, and Location context. These lines repeat the counts in long, hard-to-read strings.
  Requirements: Show the ranked areas in one table below the map with unique visitor and page view columns, as the mobile Locations table does. Mark the evidence of each area with a pill: `Edge`, `IP estimate`, or `Edge + IP`. List browser language, browser time zone, local network, and unknown location rows in a separate `Not on the map` group. Keep the map caption and the DB-IP attribution. Show the table without the map when nothing maps, and show the locations placeholder when the report is empty.
  Validation: Browser tests confirm the table rows, pills, column counts, signal group, narrow-width fit, attribution, and the placeholder.
  Resolution: The web Locations panel renders the map, its caption, a `Locations` table, and the DB-IP attribution. The table ranks areas in report order with source pills and puts browser and network signals under `Not on the map`; the mixed-source pill lists the page views of each source on hover. Countries without an outline appear through their area rows. Surface-parity and dashboard browser tests cover the table at 375 and 1280 pixels, the table-only state, and the placeholder; `docs/dashboard.md` describes the table.

- [x] [I081] (P1) {F028,B189} Show city-level IP estimates on the location maps.
  Evidence: The location maps shade only countries for most traffic. F028 projects the DB-IP IP to City Lite source to country and first-level region, so the bundled snapshot discards the city names and coordinates of the source. Before F028, map points came from browser time zones placed at each zone's reference city, so all visitors on `America/New_York` appeared at New York.
  Requirements: Keep the English city name and coordinates of each DB-IP network in the bundled snapshot. Add a map point for each IP-estimated city that agrees with the counted area, labeled as an IP estimate. Keep trusted edge coordinates as the preferred point source. Show city-level IP estimates in web, mobile, the traffic export location label, the privacy page, and the documentation.
  Validation: Unit and HTTP tests cover city lookups, point aggregation, and area agreement. Browser and mobile app-flow tests cover IP city points and their labels.
  Resolution: The bundled snapshot is now the gzip-compressed `configs/geoip/dbip-city.mmdb.gz` (`DBIP-City`) with English city names and coordinates; the loader verifies it at startup within a 512 MiB size limit. One resolver feeds the location report, recent visits, and the CSV export. The locations API replaced `edge_points` with `points`. A visit without trusted edge coordinates adds an `ip_geo` city point when the estimate agrees with the counted country, region, and any edge city; point confidence averages edge observations only. Web and mobile label IP points as estimates, and web map labels no longer overlap. Privacy, resource, API, dashboard, setup, and snapshot documents describe city estimates.

- [ ] [I080] (P2) Put sign-in in the public landing hero.
  Evidence: The hero buttons on `/` and `/login` are View licensing and Explore resources. The closing call to action reads Use the header sign-in. The page shows no image of the dashboard.
  Requirements: Put the shared Google sign-in action in the hero with one line about the next step. Add a current dashboard screenshot and a widget example. Shorten the headline to one promise, and keep the four collectors as the second section.
  Validation: Public page browser tests confirm the hero sign-in action and the canonical metadata of `/` and `/login`.

- [ ] [I079] (P1) Apply one design system to the public pages, dashboard, and test pages.
  Evidence: Public pages use a dark theme with a display typeface and yellow accents. The dashboard uses default Bootstrap light styling with blue accents. The widget test page uses a black header on a white page. In a new browser profile, public pages open in the dark theme and the dashboard opens in the light theme.
  Requirements: Define shared color, type, spacing, and radius tokens through the shared `mpr-ui` layer, and apply them to every surface. Use one theme preference across public pages, the dashboard, and test pages.
  Validation: Browser tests confirm the shared tokens and theme persistence across a public page, the dashboard, and a test page. Capture light and dark screenshots of each surface.

- [ ] [I078] (P1) Split the web dashboard page into ES modules.
  Evidence: `web/app/index.html` has 10,030 lines, including about 8,560 lines of inline script for every dashboard view. `.mprlab/AGENTS.FRONTEND.md` requires ES modules, `// @ts-check`, and JSDoc contracts.
  Requirements: Move the dashboard script into ES modules for the site list, site tabs, feedback, subscribers, traffic, health, LA Sentry, reports, account settings, and the API client. Keep endpoint paths and labels in shared constants. Keep public behavior unchanged.
  Validation: The existing dashboard browser suites pass before and after the refactor. Browser type checks cover the new modules.

- [ ] [I077] (P2) Make field help and section tabs usable by keyboard and on narrow screens.
  Evidence: The help buttons beside Name, Allowed origins, and Owner email use `tabindex="-1"` with focus-triggered popovers, so keyboard users cannot open them. The section tabs use `role="tab"` without a `tablist` container or `aria-controls`. At a width of 390 pixels, the six tabs wrap into two rows.
  Requirements: Make each help control reachable and operable by keyboard. Complete the tab semantics, including arrow-key navigation. Keep the tabs on one scrollable row on narrow screens.
  Validation: Browser tests cover keyboard access to help, keyboard tab navigation, and the 390-pixel tab layout.

- [ ] [I076] (P2) Use one name for each concept across the web dashboard.
  Evidence: The dashboard uses `LA Sentry` for the errors tab, `Admin` for a tab that contains only team members, `Traffic widget` for the traffic pixel, a `Subscriptions` tab with a `Subscribers widget` card, both `Download CSV` and `Export CSV`, and `Login` and `Logout` header labels. The Reports header control is an unlabeled chart icon, and Account Settings contains an All sites traffic shortcut. Web traffic intervals run from 1 day to All, the report preview has no All option, and the mobile app runs from All to 1d.
  Suggested names: Errors, Team, Traffic snippet, Subscribers, Export CSV, Sign in, and Sign out.
  Requirements: Select one term for each concept. Apply it to the web dashboard, public header, test pages, mobile app, and `docs/dashboard.md`, and record new terms in `.mprlab/TERMINOLOGY.md`. Give the Reports header control a visible label. Move the All sites traffic shortcut from Account Settings to the header navigation. Use one interval order and one interval set on every traffic surface.
  Validation: Browser and mobile flow tests assert the selected labels and interval order.

- [ ] [I075] (P1) Show complete feedback timestamps and a clear notification state.
  Evidence: The Feedback table shows only a date because `formatTimestamp` uses `toLocaleDateString`. The Delivery column shows `no` when the owner notification was not mailed or texted.
  Requirements: Show the relative time, and make the exact local date and time available on hover and to assistive technology. Rename Delivery to Owner notified, and show Mailed, Texted, or Not sent.
  Validation: Browser tests check the rendered times and each notification state.

- [ ] [I074] (P1) Relax the default dashboard auto logout.
  Evidence: `normalizeAutoLogoutSettings` in `web/app/index.html` enables auto logout by default. The reminder appears after 60 seconds without input, and sign-out follows at 120 seconds. Browser `localStorage` stores the choice under `loopaware_dashboard_auto_logout`, so each new browser starts with the default.
  Open decision: Disable auto logout by default, or keep it enabled with a reminder after at least 30 minutes.
  Requirements: Apply the selected default. Store the operator's choice with the account through the API so that every browser uses it.
  Validation: Browser tests cover the default, a saved account preference in a second browser context, and the reminder timing.

- [ ] [I073] (P1) {B190} Prefill and explain the new-site inputs.
  Evidence: The new-site Owner email field starts empty. Allowed origins rejects a bare domain such as `myblog.com` because the value must include a protocol. Traffic collection appears as a dropdown with one sentence of help, and the choice is permanent after creation.
  Requirements: Prefill Owner email with the signed-in account email. Accept a bare hostname and store it with `https://`. Present Individual visits and Daily counts only as an explicit choice that states the stored data and available metrics of each.
  Validation: Browser tests cover the prefilled email, bare-domain normalization, and the selected traffic profile after creation.

- [x] [I072] (P1) {B189,F028} Merge traffic geography across location sources.
  Web, mobile, and scheduled reports group visits by verified country and subdivision. Maps use complete country totals and trusted coordinate points, with browser hints shown as context. The DB-IP credit follows the selected traffic even when the ranked rows exclude its estimates.
  HTTP checks covered shared IPs, changing networks, anonymous page views, historical IP data, aliases, partial edge evidence, and ranking before the row limit. The affected Go packages passed under the race detector. Chromium dashboard, surface, proxy, and resource checks passed, along with the mobile component, API, type, and staging checks. The independent review verified the fixes. Validation followed the requested focused scope.
  The branch review fixes resolve the bundled Berlin and District of Columbia labels, unify `UK` and `GB`, group identical coordinates, associate each point with its counted areas, distinguish unresolved countries, and apply canonical tie order before the row limit.
  All six HTTP regressions passed. The affected Go packages passed under the race detector, along with 63 Chromium dashboard cases, 11 surface-parity cases, and 125 mobile app-flow cases. Mobile API boundary checks, browser and mobile type checks, and the generated map check passed. The independent reviewer confirmed all six fixes.
  Changed files include `ARCHITECTURE.md`, `Dockerfile`, `docs/api.md`, `docs/dashboard.md`, `internal/api/admin.go`, `internal/api/admin_helpers_test.go`, `internal/api/admin_test.go`, `internal/api/location_rollup.go`, `internal/api/site_stats.go`, `internal/api/site_stats_additional_test.go`, `internal/api/templates/traffic_report_email.txt`, `internal/api/traffic_geolocation_transport_test.go`, `internal/api/traffic_report_schedule.go`, `internal/api/traffic_report_schedule_test.go`, and `internal/api/traffic_unique_transport_test.go`.
  Other changes include `internal/ipgeo/LICENSE.unicode`, `internal/ipgeo/README.md`, `internal/ipgeo/generate_subdivisions.go`, `internal/ipgeo/subdivision_data.go`, `internal/ipgeo/subdivisions.go`, `internal/ipgeo/subdivisions_test.go`, `mobile/App.tsx`, `mobile/scripts/test-api-boundaries.mjs`, `mobile/scripts/test-app-flow.mjs`, `mobile/src/api.ts`, `mobile/src/location-map.ts`, `mobile/src/location-world.ts`, and `mobile/src/types.ts`.
  Test and web changes include `tests/fixtures/location-rollup.json`, `tests/scripts/generate-location-world-map.mjs`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-surface-parity.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/seo-public-pages.spec.js`, `web/app/index.html`, `web/resources/index.html`, `web/resources/visitor-location-signals/index.html`, and this tracker.

- [x] [I071] (P2) Stream detailed traffic exports in bounded pages.
  The export resolved every visit location before sending any CSV records. A focused HTTP test reproduced the delay.
  The export reads up to 256 visits per page and starts sending rows while later lookups are pending. It releases SQLite before writing each page.
  Focused race tests passed for 600 visits, timestamp ties, concurrent inserts, and lookup failures before and during the response. The interval export checks passed.
  Changed files include `internal/api/admin.go`, `internal/api/middleware.go`, `internal/api/traffic_export_transport_test.go`, and this tracker.

- [x] [I070] {F026} Use segmented date-range buttons in the web report preview.
  Show 1 day, 7 days, and 30 days as a single compact control. Check pointer and keyboard selection, the 30-day default, narrow layout, and preview updates through the browser.
  The existing dropdown failed the new browser expectation. All 12 report browser tests and the browser type check passed with the segmented control, including custom report selection, navigation, sort retention, and cancellation of an obsolete preview request.
  The first CI run found that a site traffic test matched both 7-day labels. Scoped the test to the site traffic control. All 10 surface parity checks and the browser type check passed.
  Final `make ci` passed, including all 501 browser and API integration cases.
  Changed files include `web/app/index.html`, `tests/specs/dashboard-report-trend.spec.js`, `tests/specs/dashboard-surface-parity.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [I069] {F027} Unify the portfolio report sort controls.
  Select Visitors, Visits, or Sites directly. Selecting the active field again reverses the order.
  Use the web table headings and mobile summary cards. Show the active direction and retain it across date-range changes and report reentry.
  Verify both directions and displayed row order in the browser and mobile app-flow tests.
  The new expectations reproduced the old browser labels and missing mobile buttons. Twelve report browser tests, 120 mobile app-flow checks, and both type checks passed. The source and prepared mobile dependency audits reported zero vulnerabilities.
  Final `make ci` passed, including all 501 browser and API integration cases.
  Changed files include `web/app/index.html`, `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `tests/specs/dashboard-report-trend.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [I068] Compact the mobile Statistics screen.
  Lead with All-sites traffic. Show Visitors, Visits, and Sites in one summary row when the cards and their counts fit at the current text size.
  Put each site name beside its right-aligned visit and unique visitor counts. Keep the heading and counts accessible at larger text sizes.
  The report heading receives accessibility focus on entry. Each site row exposes both counts to screen readers. When larger text needs more room, the totals and site row contents use the full width.
  Validation: App-flow regressions reproduced the old heading and the cramped large-text rows. `make mobile-check` passed with 116 app-flow scenarios, API checks, and TypeScript checks. An iPhone SE simulator running iOS 27.0 verified the three-column summary and aligned rows at standard text size in Dark mode. In Light mode, a live switch to the largest accessibility text size preserved the heading, all totals, scrolling, and navigation from a site row.
  Final `make ci` passed, including all 496 browser and API integration scenarios.
  The review follow-up uses native text width and available card width to keep larger totals readable. The app-flow regression checks a live count increase and returns the summary to one row when more width is available.
  All 117 mobile app-flow checks and TypeScript checks passed. On a 375-point iPhone SE simulator running iOS 27.0, an automatic refresh from `1,624` to `100,000` stacked the summary without splitting the count. The site row stayed aligned.
  Final `make ci` passed after the review follow-up, including all 496 browser and API integration scenarios.
  Files: `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `docs/dashboard.md`, and this tracker.

- [x] [I067] Simplify the mobile site picker.
  The horizontal strip shows the site name, origin, and role. Wider cards adapt to the system text size. The selected card stays highlighted, and the dashboard tabs take the place of the duplicate header. Each chevron appears only while the strip can scroll in that direction.
  The app-flow regressions reproduced the duplicate name and verified the measured scroll boundaries, filtering, selection restoration, and increased card width at larger text sizes. An iPhone SE simulator running iOS 27 verified swipes at both ends and in the middle, selection and filtering, and the restored selection in Dark mode with accessibility text sizing.
  `make mobile-check` passed, including all 114 app-flow scenarios and the mobile API and type checks.
  Final `make ci` passed with Java 21 and Gateway v9.1.0, including all 496 browser and API integration scenarios.
  Review follow-up keeps the active site name above the tabs while the filter hides its card. The strip reveals the selected card using its measured position and places the chevrons at the physical scroll edges. The restoration test asserts the native scroll request.
  An iPhone SE simulator running iOS 27 in right-to-left mode verified both scroll edges, the middle of the strip, filtered and empty results, and restoration of the selected card after relaunch.
  The review follow-up passed `make mobile-check`, including all 115 app-flow scenarios plus mobile API and type checks.
  Full `make ci` passed again after the review fixes with Java 21 and Gateway v9.1.0, including all 496 browser and API integration scenarios.
  Changed files include `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `docs/dashboard.md`, and `.mprlab/ISSUES.md`.

- [x] [I065] Show recorded portfolio visits and unique visitors with graph hover values.
  Keep the Visits and Unique legend and numeric totals. Sum recorded detailed-site unique visitors, with daily-count sites contributing zero to portfolio totals, daily trends, and site rows. Show the exact date and counts when hovering over the plot.
  Update the canonical report API, repository-owned consumers, documentation, and public contract tests together. Keep individual daily-count collection semantics and authorization intact.
  Validation: Pre- and post-implementation architect reviews approved. Focused HTTP/email regressions, all 371 browser regressions, and mobile boundary/type checks plus 110 iOS/Android app-flow scenarios pass. Screenshot review found a narrow-screen tooltip wrapping issue; its new regression reproduced the defect before the width fix. All seven graph cases pass again and final screenshots confirm readable values. Final JavaScript checks and `make ci` pass, including all 496 browser and API integration scenarios.
  Files: `web/app/index.html`, `internal/api/aggregate_portfolio.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/templates/portfolio_traffic_report_email.txt`, `internal/api/aggregate_reports_test.go`, `internal/api/portfolio_traffic_report_test.go`, `internal/api/portfolio_visible_transport_test.go`, `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/src/types.ts`, `mobile/scripts/test-api-boundaries.mjs`, `mobile/scripts/test-app-flow.mjs`, `tests/specs/dashboard-report-trend.spec.js`, `tests/package.json`, `docs/api.md`, `docs/dashboard.md`, and `docs/integrations.md`.

- [x] [I066] Open sites on the first Traffic tab.
  Order tabs as Traffic, Feedback, Subscriptions, Health, LA Sentry, and authorized Admin. Select Traffic when a site opens, while preserving explicit tab choices during background updates and a return from Reports to the same site.
  Validation: All three focused browser cases pass at desktop and phone widths, covering initial opening, site changes, background updates, and report return. All 371 browser regressions pass, including role visibility and existing feedback/widget flows. JavaScript checks and screenshot review pass. Final `make ci` passes, including all 496 browser and API integration scenarios.
  Files: `web/app/index.html`, `tests/specs/dashboard-navigation.spec.js`, `tests/specs/dashboard-allowed-origins.spec.js`, `tests/specs/dashboard-feedback.spec.js`, `tests/specs/dashboard-site-actions.spec.js`, `tests/specs/dashboard-snippets.spec.js`, `tests/specs/dashboard-surface-parity.spec.js`, `tests/package.json`, and `docs/dashboard.md`.

- [x] [I063] Fill the desktop Sites panel between the header and footer.
  Keep equal header and footer margins, scroll the list inside the panel, and adapt to viewport and shell size changes. Preserve the stacked layout on narrow screens.
  Implemented a sticky desktop panel sized from the viewport and measured header/footer heights. Kept complete selected rows visible at fractional scroll boundaries after architect review.
  Validation: The browser regression failed before implementation. All 56 focused dashboard scenarios pass, including shell resizing, search, list scrolling, creation, deletion, and narrow screens. `make lint-js` and screenshot review pass. Final `make ci` passed with all 491 browser and API integration scenarios.
  Files: `web/app/index.html`, `tests/specs/dashboard-layout.spec.js`, `tests/package.json`, `docs/dashboard.md`.

- [x] [I064] Show report request trends on a graph with labeled axes.
  Replace the daily-count and mixed-profile report bars with the shared chronological graph. Label dates in UTC and the recorded-request scale. Explain the daily-count unique-visitor state.
  The shared graph now plots every date, spaces sparse dates by elapsed UTC time, and shows markers with exact date/count descriptions. Daily-count and mixed reports plot requests; detailed reports retain visits and unique visitors. Daily-count table cells show `Not collected (daily counts)`.
  Validation: The missing-graph browser regression failed before implementation. All 56 focused dashboard scenarios pass, covering aggregate and mixed reports, zero counts, a single day, sparse dates, and existing detailed graphs. `make lint-js` and graph screenshot review pass. Final `make ci` passed with all 491 browser and API integration scenarios.
  Files: `web/app/index.html`, `tests/specs/dashboard-report-trend.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `tests/package.json`, `docs/dashboard.md`.

- [x] [I062] (P1) Exclude genuine internal clients from detailed traffic.
  Resolve the client address through the trusted proxy boundary once. Exclude private, loopback, link-local, unspecified, and multicast addresses when analytics.exclude_private_ips is true.
  Require the explicit setting, enable it in the production config, and allow intentional private traffic in the isolated integration config. Preserve pixel response, origin/input validation, and aggregate daily-count semantics.
  Preserve historical proxy-IP rows because their original public client identity was not retained.
  Validation: The collection regression reproduced internal-address inclusion before the fix. Focused HTTP coverage proves each excluded address class, disabled policy, uncached pixel responses, unresolved-address errors, and public report totals. Required, null, and nonboolean configuration cases pass, as do server-entrypoint tests for both policies. Independent architect review approved the result. Final `make ci` passed, including all 484 browser and API integration scenarios.
  Files: `internal/api/public.go`, `internal/api/visit_collector.go`, `internal/api/traffic_identity_transport_test.go`, public-handler constructor test callers, `internal/serverconfig/config.go`, `internal/serverconfig/traffic_identity_test.go`, `cmd/server/main.go`, `cmd/server/traffic_identity_test.go`, config-audit/server fixtures, `configs/config.loopaware.yml`, `tests/configs/config.loopaware.yml`, `Makefile`, and `docs/setup.md` / `docs/api.md` / `docs/integrations.md`.

- [ ] [I061] (P1) Label time-zone location estimates at their supported precision.
  The tyemirov.net thirty-day export inspected on November 19 contains 105 page views and 60 unique visitor identifiers in the Los Angeles bucket.
  Every row uses source timezone, signal America/Los_Angeles, and locale en-US. Every edge geo field is empty.
  The city name comes from a fixed timezone anchor. Its score of 60 comes from locale and timezone country agreement.
  Use time-zone or regional wording for this source and reserve city-level claims for city-level evidence. Preserve the recorded counts and source details.


- [x] [I060] Show recorded numeric visitor totals on mobile Statistics.
  Show the available unique visitor count across detailed sites in a mixed report.
  Label the metric Recorded unique and show zero for sites and reports with no traffic.
  Preserve daily request counts for daily-count sites.
  The numeric tile sums the available detailed visitor counts when the API reports an incomplete combined visitor total.
  Empty rows retain zero counts. The explanatory warning paragraph is removed.
  Focused validation passed with `make mobile-check`, including 110 mobile flow checks.
  Chromium previews verified a mixed report at 320 pixels in dark mode and zero traffic at 393 pixels in light mode.
  Changed files include `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `docs/dashboard.md`, and this tracker.
  The regression reproduced the warning before the change. Final `make ci` passed with 110 mobile flow checks and 484 browser and API integration tests.


- [x] [I059] Replace mobile location tags with a ranked table.
  Keep the compact map and show aligned unique visitor and page view counts.
  Select a row or bubble to show the location source and confidence inline. Keep non-mappable counts below the ranked locations.

  The table ranks mapped locations by unique visitors and page views. The compact map labels and highlights the selected bubble. The selected row shows its location details beneath the counts.
  The mobile flow checks cover ordering, unmapped counts, selection, overlapping bubble targets, rotation, and map image errors. The browser suite checks that one escaped Unicode selection label renders at phone width. A Chromium component preview verified the layout in dark mode at 320 pixels and light mode at 393 pixels.
  Final `make ci` passed with 99 mobile flow checks and 484 browser and API integration tests.
  Changed files include `mobile/App.tsx`, `mobile/src/location-map.ts`, `mobile/scripts/test-app-flow.mjs`, `tests/specs/dashboard-surface-parity.spec.js`, `docs/dashboard.md`, and this tracker.


- [x] [I058] (P1) Reorganize the README and preserve the reference material
  Goal:
  Give readers a concise product overview and a complete first-feedback procedure.

  Requirements:
  - Move detailed setup, API, dashboard, integration, development, and deployment material into focused guides.
  - Correct outdated claims, examples, hostnames, and related references.
  - Preserve substantive details and record their destinations.

  Validation:
  Independent semantic review covered all 581 source units and found no unresolved losses.
  Independent architecture review passed after the factual corrections.
  All 46 local links, 31 Make references, and 48 API route entries passed their checks.
  The complete YAML example matched the tracked runtime configuration.
  Documentation language checks and `git diff --check` passed.

  Governor structural checks passed with six unchanged differences in managed guides.
  Application tests and lifecycle operations were outside this documentation change.

  Resolution:
  Reduced the README from 927 lines and 7,382 words to 117 lines and 884 words.
  Preserved detailed instructions in six focused guides.
  Corrected collection, privacy, access, origin, configuration, and publication statements.
  Updated the related product, architecture, and React Native references.

  Changed files:
  `README.md`, `PRD.md`, `ARCHITECTURE.md`, `clients/react-native/README.md`, and this tracker.
  New guides: `docs/setup.md`, `docs/api.md`, `docs/dashboard.md`, and `docs/integrations.md`.
  Also added: `docs/development.md` and `docs/deployment.md`.

- [x] [I057] (P1) Reduce Google Play status polling
  Goal:
  Reduce release-state requests during Google Play publication.

  Evidence:
  Google Play returned HTTP 403: `Listing releases quota exceeded`.
  The manifest sets Google Play polling intervals from one to thirty seconds.

  Requirements:
  - Set the polling intervals from five to fifteen minutes.
  - Use six completion attempts and keep the four-hour publication limit.
  - Keep CI disabled and preserve the internal testing destination.

  Validation:
  Gateway `v9.1.2` captured the new polling values and the four-hour publication deadline.
  The compiled schedule permits six attempts with one hour of polling delays per completion sequence.
  Request time also uses the shared publication deadline.
  The Governor structural check passed with six existing managed-document differences.
  The changed-prose check and `git diff --check` passed.

  Resolution:
  Google Play completion polling uses intervals from five to fifteen minutes.
  Slower completion polling does not change the failed preflight response.
  Quota recovery requires a later successful provider read.

  Changed files:
  `.mprlab/deploy/resources.yml` and this tracker.


- [x] [I056] (P1) Omit CI from the deployment lifecycle
  Goal:
  Obey the operator instruction to run `make deploy` without `make ci`.

  Requirements:
  - Disable the manifest CI stage.
  - Keep the release, publication, and deployment stages.
  - Keep the shared Caddy policy and application destinations.

  Validation:
  Gateway `v9.1.2` captured `ci.enabled: false`. The shared Caddy policy fingerprint remains equal to the provider fingerprint.
  The Governor structural check passed with six existing managed-document differences.
  The changed-prose check and `git diff --check` passed.

  Resolution:
  The manifest disables the CI stage. `make deploy` retains artifact preparation, publication, and activation.

  Changed files:
  `.mprlab/deploy/resources.yml` and this tracker.


- [x] [I055] (P1) Budget the complete Gateway deployment pipeline
  Goal:
  Give the v9 full deployment pipeline enough time for its declared phases.

  Evidence:
  Gateway v9 uses `app-deploy` for the complete public `deploy` command and inherits its deadline into each phase.
  The inherited activation budget was 20 minutes. The first attempt reached mobile preparation after 12 minutes and 32 seconds.
  Its native operation had approximately 448 seconds left. This parent also clips the declared four-hour publication window.

  Requirements:
  - Set the overall completion budget to five hours and 30 minutes.
  - Preserve CI at 30 minutes, release at 30 minutes, and publication at four hours.
  - Keep all polling intervals, resource identities, and private input references unchanged.
  - Record that the shared operation key also raises the aggregate activation ceiling.

  Budget basis:
  The overall budget covers the existing phase windows, a 20-minute activation allowance, and a 10-minute orchestration allowance.

  Validation:
  Verify inherited phase deadlines through the installed SDK, then complete required CI.

  Results:
  The new regression failed with the 20-minute parent and both phase windows clipped to approximately 1200 seconds.
  All 30 installed-SDK policy cases pass after the change. The official scope function retains the declared phase windows.
  The test injects the observed parent deadline at the phase boundary. It does not execute provider operations.

  Governor structural checks and scoped language checks pass. Independent review found no remaining defects.

  The final Gateway-owned `make ci` passed on source `2ffce9c` with Gateway `v9.1.0`.
  All 483 browser/API cases, 93 mobile app-flow cases, and 30 policy cases passed.

  Resolution:
  The full deployment budget is five hours and 30 minutes.
  The installed SDK preserves the declared release and publication windows.

  Changed files:
  `.mprlab/deploy/resources.yml`, the deployment policy tests, `README.md`, and this tracker.

- [x] [I054] (P1) Use the web world map on mobile
  Goal:
  Use the same world geography and projection on both LoopAware surfaces.
  Requirements:
  - Generate web and mobile map geometry from one source.
  - Show proportional location bubbles on mobile with readable location counts.
  - Preserve light and dark themes, empty states, and aggregate traffic restrictions.
  Validation:
  - Verify the real web dashboard and mobile app entry point.
  - Verify generated assets and mobile source staging.
  Result:
  The new app-flow and API tests failed before the application changes.
  Web and mobile share generated geography and projection code.
  Mobile uses base64 SVG images with native text counts, theme colors, and explicit image failure state.
  The API rejects invalid coordinates and empty labels before map rendering.

  A public regression reproduced a Unicode truncation error. Code-point truncation corrected that error.
  Focused checks passed: five browser cases, 86 mobile app-flow cases, API boundaries, and mobile type checks.
  Final `make ci` passed: 480 browser/API cases, 86 mobile app-flow cases, and 29 publication-policy cases.
  Backend checks, race checks, source staging, and both production JavaScript bundles passed.
  Validation used the repository-pinned Gateway `v8.0.1` through `MPRLAB_GATEWAY_EXECUTABLE` in the environment.

  PR 427 integration preserves the current Statistics screen, trend graph, shared geography, and unique-visitor counts.
  The map has location controls and a maximum width of 720 points. Selection remains after rotation.
  Unknown locations appear below the map. Image failures preserve the location counts.

  The 93 mobile app-flow checks pass, including selection, width changes, themes, and image failures.
  Full local `make ci` passes all 483 browser/API cases and 29 publication-policy cases.
  Independent review found no remaining defects in the integrated source.
  Changed files for this integration: `mobile/App.tsx`, `mobile/src/location-map.ts`, `mobile/scripts/test-app-flow.mjs`, and `README.md`.

  Independent review found no remaining code defects after the Unicode correction.
  Reviewer: `/root/review_parity`. Requested model and effort: `gpt-6-astra`, `high`.
  The reviewer confirmed the model. Separate runtime effort confirmation was unavailable.

  Validation uses the iOS and Android app-flow harnesses and Chromium image decoding.
  These results do not establish native visual verification.
  Changed files: `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/src/location-map.ts`, `mobile/src/location-world.ts`,
  `mobile/scripts/test-app-flow.mjs`, `mobile/scripts/test-api-boundaries.mjs`, `web/app/index.html`,
  `tests/scripts/generate-location-world-map.mjs`, `tests/specs/dashboard-surface-parity.spec.js`, and `README.md`.


- [x] [I053] (P1) Move the mobile Trend card and show a line graph
  Goal:
  Show changes in traffic over time near the bottom of the Traffic tab.

  Requirements:
  - Put Trend after Locations on detailed sites.
  - Replace the daily bars with a line graph in chronological order.
  - Show all returned dates for the selected interval.
  - Label the X axis `Date (UTC)`.
  - Label the Y axis `Unique visitors` for detailed sites and `Requests` for aggregate sites.
  - Keep exact daily counts available to accessibility services.
  - Show empty, zero, and single-day data correctly.

  Validation:
  - Run the changed app-flow checks before the production change.
  - Verify interval changes, site changes, and automatic data updates.
  - Run final `make ci` after the application change.

  Implementation:
  The Trend card follows Locations. Daily counts follows the aggregate-site notice.
  Native views show a line graph with date and count scales.
  The API client preserves all returned days and sorts them by date.
  Graph dimensions and label spacing adjust to the text scale.

  Validation results:
  The first app-flow test failed because the graph was absent.
  The large-text test failed before the spacing correction.
  All 83 app-flow scenarios pass after the correction.
  The checks cover iOS and Android layout events, date gaps, size changes, zero counts, and single-day data.
  `make mobile-check` passes, including TypeScript validation.
  Independent architect review found no remaining defects.

  Full `make ci` passes with the installed Gateway v8.0.1 selected through an environment variable.
  CI passes all 83 mobile scenarios, 29 deployment-policy cases, and 475 browser/API cases.
  The changed prose has no mechanical language findings. The source changes pass `git diff --check`.

  Resolution:
  The mobile Trend card shows a chronological line graph below the traffic breakdowns, with both axes labeled.

  Changed files:
  `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/scripts/test-app-flow.mjs`, `README.md`, and this tracker.

- [x] [I052] (P1) Show collected favicons in mobile site cards
  Goal:
  Identify each site with its collected favicon beside the site name.

  Requirements:
  - Show the favicon on the left of the name in each horizontal site card.
  - Keep the current card width and height.
  - Keep the role on its current line.
  - Use the stored favicon URL and the active authenticated API client.
  - Keep the site name available when the favicon is absent or cannot be shown.
  - Keep selection, filtering, and accessible names unchanged.

  Validation:
  - Add public app-flow cases before production changes.
  - Verify PNG, SVG, ICO, missing images, failures, and updated image URLs.
  - Compare native card dimensions with and without favicons.
  - Verify narrow layouts and large text in software test environments.
  - Run final `make ci` after the last application change.

  Implementation:
  - Add a 16-pixel decorative image inside the existing site-name line.
  - Keep the role line and card dimensions unchanged.
  - Reuse authenticated image transfer and foreground updates.
  - Limit favicon transfers to four concurrent requests and each image to 128 KiB.
  - Cancel obsolete requests and reset image state when the account or image URL changes.
  - Add Expo Image 57.0.5 and regenerate the native dependency inputs.

  Validation results:
  - The new app-flow test failed because the site card did not load its favicon.
  - All 64 public mobile app-flow scenarios pass after the change.
  - API boundary checks cover image addresses, size limits, and queue cancellation.
  - iOS 27 and Android 17 render PNG, SVG, ICO, and generic binary ICO responses.
  - Normal and large-text card dimensions match with and without images on both platforms.
  - Filtered site selection passes on both platforms.
  - Native dependency preparation passes.
  - Independent architect review finds no product blocker. Its test synchronization corrections are applied.

  - Final `make ci` passes with the installed Gateway v7.0.9 runtime.
  - CI passes 64 mobile scenarios, 29 deployment-policy cases, and 475 browser/API cases.
  - Changed prose passes the language review and `git diff --check` passes.

  Resolution:
  The mobile site cards show stored favicons and keep their existing dimensions.

  Changed files:
  `.mprlab/ISSUES.md`, `.mprlab/TERMINOLOGY.md`, `README.md`,
  `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/src/avatar.ts`,
  `mobile/package.json`, `mobile/package-lock.json`,
  `mobile/scripts/test-api-boundaries.mjs`, `mobile/scripts/test-app-flow.mjs`,
  and their generated copies in `mobile/prepared/`.
  Native dependency inputs include `mobile/prepared/ios/Podfile.lock`,
  `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`, and `mobile/prepared/native-preparation.json`.

- [x] [I051] (P1) Keep the mobile site filter in the Sites row

  Goal:
  Use the space between `SITES` and the search icon for the open site filter.

  Requirements:
  - Keep the site cards at the same vertical position when search opens.
  - Preserve matching, clearing, keyboard behavior, and selected-site state from F020.

  Validation:
  - Add the public app-flow regression before production edits.
  - Measure native layout with search closed and open.
  - Verify narrow screens, large text, and Light and Dark themes.
  - Run focused mobile checks and final stack `make ci`.

  Implementation:
  The field occupies the space between `SITES` and the search icon.
  The row reserves the necessary height for the current text size.
  Filtering, clear, close, keyboard dismissal, and selected-site behavior remain available.

  Validation results:
  The public regression first failed because the field occupied a separate row.
  All 58 app-flow cases passed after the final mobile change.
  Native Light and Dark checks passed, including large text and keyboard use.
  The site-card position stayed at 170 points on iOS and 436 pixels on Android when the field opened with large text.
  B160 records a separate error in the unchanged selected-site header.

  Final `make ci` passed. P004 records the selected runtime and complete validation result.

  Changed files:
  `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `README.md`, and this tracker.

  Resolution: The site filter stays in the Sites row and preserves the site-card position.

- [x] [I050] (P1) {B147} Remove Recent visits from the mobile app
  Goal:
  Simplify the mobile traffic view through removal of the `Recent visits` section.

  Evidence:
  The owner supplied a mobile screenshot on October 27, 2026, and requested removal of this section.
  `TrafficSection` in `mobile/App.tsx` displays individual visits from `stats.recent_visits`.

  Requirements:
  - Remove the `Recent visits` card, its individual visit rows, and its empty state from the mobile app.
  - Remove mobile display code and imports used only by this section.
  - Keep the other mobile traffic sections and metrics available.
  - Limit the change to the mobile interface and its tests.

  Validation:
  - Open mobile traffic with populated visit data and verify the `Recent visits` section is absent.
  - Repeat with empty visit data and verify its empty state is absent.
  - Change the selected site and traffic interval and verify the section remains absent.
  - Verify the other traffic sections remain usable in an iOS simulator or Android emulator.

  Status:
  Removed the card, its visit rows, its empty state, the unused row component, and its unused type import.
  Added public app-flow coverage for empty and populated visit responses across site and interval changes.
  The new regression failed before the interface change.
  `make mobile-check` passed all 17 app-flow scenarios, API checks, and TypeScript checks.
  Native Maestro checks passed in Expo Go 57 on the iPhone 18 Pro simulator with iOS 27.0.
  A visual check confirmed that Locations ends the Traffic view with the other traffic sections intact.
  Independent review found no blocking code findings.
  The native adapter staged the current product source, and both production JavaScript bundles compiled.
  Native configuration and dependencies required no changes.

  Previous CI result:
  Final CI passed security, lint, Go tests, race checks, mobile checks, and native validation.
  It stopped at the existing B147 archive `ETARGET` recovery case with Gateway v7.0.8.
  The deployment tests passed 17 cases before that first failure.
  Gateway v7.0.9 now passed all 20 B147 policy cases.
  Full local `make ci` passed, including all 475 browser integration cases.


  Changed files:
  `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, and this tracker.

  Resolution:
  Complete local `make ci` passed with Gateway v7.0.9.
  [Automatic CI run 40803445048](https://github.com/tyemirov/loopaware/actions/runs/40803445048) passed for revision `ff80177`.
  All six matrix jobs and the aggregate `test` gate passed.

- [x] [I048] (P1) Update the approved managed governance files
  Goal: Satisfy the reviewed production preflight prerequisite.
  Requirements: Use the frozen Governor inputs. Preserve local rules, issue history, and private inputs.
  Validation: All twelve managed differences matched the approved preflight record. The frozen Governor check passed.
  The issue format has the approved SHA-256. The root retains the local classification and archive rules.
  The document check found no new findings outside preserved text and the exact deployed issue format.
  Resolution: Updated the managed guides and policy. Preserved application records and private inputs.
  Changed files: `.gitignore`, `AGENTS.md`, the ten managed guide documents, and this issue tracker.

- [x] [I047] (P1) {B135,B136,B137} Use the explicit shared theme control contract
  Goal: Complete the repository part of shared I010.
  Requirements: The switch defines light and dark choices. The shared manager owns cross-page theme storage.
  Deliverables: Replace obsolete selectors and declare `loopaware_public_theme` as the application storage key.
  Validation: Browser checks verified pointer selection, keyboard selection, and reload for every mode.
  The real resource page rejects alias access and uses one canonical write for each selection.
  Resolution: Removed the obsolete storage bridges and all resource script references. The manager owns the canonical key.
  Canonical mobile preparation refreshed the changed Makefile receipt. Final `CI=1 make ci` passed, including all 474 browser and API scenarios.

- [x] [I046] (P1) Stop Dependabot pull requests.
  Goal: Stop Dependabot version updates and automated security fixes.
  Requirements:
  - Set `open-pull-requests-limit: 0` for all six dependency roots.
  - Require disabled automated security fixes in the repository audit.
  - Keep secret scanning and push protection enabled.
  Validation: Final `CI=1 make ci` passed, including all 474 browser and API scenarios.
  YAML parsing confirmed zero pull-request limits for all six dependency roots.
  The workflow audit, shell syntax check, changed-prose check, and `git diff --check` passed.
  The GitHub API confirmed disabled automated security fixes, enabled secret scanning, and enabled push protection.
  The live repository audit passed both changed assertions, then stopped at existing branch-protection differences.
  The audit expects one approval and last-push approval. GitHub requires zero approvals and disables last-push approval.
  Governor retained twelve existing template differences.
  Independent review found no blocking code defects.
  Resolution: The config stops version-update pull requests after merge to `master`.
  The repository audit requires disabled automated security fixes.
  Changed files: `.github/dependabot.yml`, `scripts/audit-github-repository.sh`, and `.mprlab/ISSUES.md`.

- [x] [I045] (P1) Document and verify the canonical npm publication input.
  Goal: Prevent confusion about the stored npm credential and its loading path.
  Requirements:
  - Find the existing value without output of the secret.
  - Verify the selected Gateway input contract and the npm response.
  - Update the relevant READMEs, publication guide, and config examples.
  - Preserve existing private files in the setup instructions.
  - Keep loading, authentication, and publication authority as separate results.
  Validation: The private `configs/.env.loopaware` file contains a nonempty `NPM_API_KEY`.
  Gateway v6.0.0 reads this assignment directly and supplies it to npm through standard input.
  A diagnostic with the stored value reproduced HTTP 401 from `npm whoami`.
  `npm ping` also accepted a deliberately invalid diagnostic token, so its success does not prove authentication.
  The existing credential and installed Gateway runtime remained unchanged during the diagnostic.
  `make config-audit` passed. All three README setup commands preserved existing contents on repeat execution.
  The README guide links resolve. The changed prose passed the mechanical checks and the scoped language review.
  Governor reported twelve existing template differences in unchanged files.
  Independent review found no defects.
  Resolution: The documentation identifies the stored credential and its verified loading path.
  The installed runtime still rejects the identity check. The cause of that endpoint rejection remains unconfirmed.
  Gateway B650 removes account probes and reports local input validation without a registry authorization claim.
  Public CLI and Ansible regressions passed with controlled providers. The corrected runtime is not installed, and live publication remains incomplete.
  Changed Files: `README.md`, `clients/README.md`, `clients/react-native/README.md`, and `docs/npm-publication.md`.
  `configs/.env.loopaware.example`, `configs/.env.loopaware.computercat.example`, and `.mprlab/ISSUES.md` also changed.

- [x] [I044] (P1) Reduce CI execution time.
  Goal:
  Complete independent CI checks concurrently without reduced test coverage.
  Requirements:
  - Separate static checks, backend tests, mobile checks, and three integration shards.
  - Give each integration shard a separate runner and database.
  - Keep the required `test` result dependent on all checks.
  - Align Go and npm caches with the Makefile paths.
  - Cache Gradle dependencies and install prepared mobile dependencies once per Make invocation.
  Validation:
  The unchanged local CI result from B117 applies before this change.
  GitHub run `36180983246` passed in approximately 20 minutes, including 10.5 minutes for 473 integration tests.
  The shard regression failed before the correction and passed after it.
  Shard 2 passed all 155 tests through the real integration runner in 3.1 minutes.
  Workflow syntax, security checks, and native preparation passed.
  The Make execution plan installs prepared dependencies once for both mobile checks.
  Final `make ci` passed, including all 473 browser and API tests.
  The final log is `/tmp/loopaware-i044-final-ci.log`.
  Resolution:
  GitHub runs independent checks and three integration shards concurrently. The required `test` result includes every matrix job.
  Go and npm use the repository cache paths. Java setup caches Gradle dependencies.
  The Makefile installs prepared mobile dependencies once. Native preparation refreshed its records and generated Xcode project.
  The changed prose passed the language review. Existing language findings remain outside this issue.
  Hosted duration after this change is not yet measured.
  Changed Files:
  `.github/workflows/ci.yml`, `Makefile`, `scripts/audit-github-workflow.py`, and `.mprlab/ISSUES.md`.
  `tests/scripts/run-integration.sh`, `tests/scripts/test-integration-runner.sh`, `tests/mobile/store-bundles.mjs`, and `tests/mobile/android-config.mjs`.
  `mobile/prepared/source-preparation.json`, `mobile/prepared/native-preparation.json`, and `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`.

- [x] [I043] (P1) Use the shared native iOS release flow.
  Goal:
  Build and sign the iOS release locally, then publish the sealed IPA through Gateway.
  Requirements:
  - Replace the cloud adapter with a native build request.
  - Preserve internal TestFlight distribution and the application version policy.
  - Read the signing identity through the canonical private input contract.
  - Remove cloud hooks, declarations, and instructions.
  - Verify the adapter, prepared source, and canonical CI.
  Deliverables:
  - Updated `.mprlab/deploy/resources.yml`, `Makefile`, and `README.md`.
  - Updated `mobile/scripts/build-store-artifact.mjs`, `prepare-store.mjs`, and `validate-mobile-config.mjs`.
  - Updated `mobile/plugins/withStoreBuild.cjs` and regenerated `mobile/prepared/`.
  - Updated `tests/mobile/apple-native.mjs` and added `ios-release.mjs` and `android-signing.mjs` in that directory.
  - Updated the Apple and mobile guides and `.mprlab/TERMINOLOGY.md`.
  - Removed `.mprlab/apple-build.json`, `mobile/scripts/build-ios.sh`, and `mobile/cloud/ci_post_clone.sh`.
  - Removed `tests/mobile/apple-cloud.mjs` and generated cloud copies.
  Validation:
  - The adapter regression failed before the change and passed afterward.
  - The native version regression failed before the plugin change and passed after preparation.
  - Native preparation and the mobile release checks passed.
  - Final `make ci` passed, including all 472 browser and API tests.
  Resolution:
  The native adapter and prepared source now use App Store Connect export. Cloud source and instructions were removed.

- [x] [I042] (P1) Prepare the current shared UI migration.
  Goal:
  Use the current shared authentication config, footer menu, and protected request transport in the browser application.
  Requirements:
  - Convert each browser config environment to `auth.providers` with its current identity and endpoints.
  - Convert the footer generator, source pages, and generated resource pages together.
  - Use literal `@latest` for all MPR UI assets.
  - Update the browser asset audit for the selected shared contract.
  - Preserve strict checks for other external assets.
  - Use shared session recovery for protected requests with authorization before domain work.
  - Preserve unrelated Apple guide changes.
  Deliverables:
  - Update production sources, fixtures, generated pages, and current documentation together.
  - Record candidate digests, native CI, public observations, and the central I009 dependency.
  Validation:
  - Use successful hosted run `34321419996` at `7bbad2db68c4bd314bd520b875b9eb4b014f870e` as the initial native CI result.
  - Record failed real config and browser regressions before production changes.
  - Verify login, restoration, recovery, one persisted mutation, logout, and footer use against the shared candidate.
  - Run final native CI after the last application change.
  - Keep shared publication and production acceptance in the central I009 record.
  Resolution:
  - Converted both auth environments, the Go renderer, and 41 static footers.
  - Preserved labels, destinations, utility links, and theme config across all 41 footers.
  - Added shared protected transport and explicit authenticated dashboard startup.
  - Passed seven candidate browser checks and 100 authentication, logout, and browser-security checks.
  - Final `make ci` passed, including all 472 integration scenarios and the mobile preparation checks.
  - Used `LOOPAWARE_TEST_SUITE=test:shared-ui make test-integration` for the focused suite.
  - Retained candidate digests and seven public HTTP observations in the migration document.
  - Preserved the unrelated Apple guide change.

- [x] [I041] (P1) {B105,B106} Use the shared Xcode Cloud release flow
  Goal:
  Build Apple release artifacts through the single MPR Lab Xcode Cloud flow.

  Requirements:
  - Apply the shared Apple guide from MPR Governor.
  - Declare each native project and shared scheme in `.mprlab/apple-build.json`.
  - Use the shared Gateway cloud operation and its recorded Apple build number.
  - Use the App Store Connect build that Xcode Cloud submits.
  - Remove local Apple release signing during the migration.
  - Keep public store release under operator control.

  Implementation:
  The shared Apple guide and related mobile rules are installed.
  Gateway F010 supplies the shared operation.
  The POSIX shell adapter invokes the compiled Gateway executable directly.
  The adapter passed its public command test with an empty tool search path.
  The Apple adapter uses the shared Gateway cloud operation.
  The Android adapter retains its registered upload identity and native builder.
  The regenerated Apple project includes automatic signing and its cloud dependency hook.
  The local Apple signing helper is removed from source and prepared output.
  Apple account setup and a hosted build remain required provider acceptance steps.

  Validation:
  The shared Apple and mobile guide checks passed.
  The full Governor check retains unrelated differences observed before this migration.
  The declaration JSON, native container, and named shared scheme checks passed.
  Initial `make ci` passed, including 465 browser tests.
  Native preparation recorded 165 files.
  Cloud forwarding, Android signing, native settings, mobile config, API, and type checks passed.
  Final `make ci` passed, including 465 browser tests.
  B105 supplies the production environment for Xcode phases.
  B106 aligns the Apple version with the current release allocation.
  Final review validation passed `make ci`, including 465 browser and API scenarios.
  The source changes are complete.
  Apple account setup and a hosted build remain separate provider acceptance steps.

  B107 through B109 correct the native scheme and dependency generation through the source plugin.
  Actual CocoaPods passed valid, missing, malformed, and unavailable-service cases.
  The deployment install preserved the dependency lock. Existing package versions and app metadata remained unchanged.
  The generated privacy reasons match the installed Expo FileSystem manifest.
  Final `make ci` passed, including 472 browser and API scenarios, native bundles, and prepared source verification.
  Hosted Apple compilation and signing remain separate acceptance steps.

- [x] [I040] (P1) {P002} Make LoopAware mobile releases portable.
  Goal:
  Build the same signed store artifacts from a repository copy and its ignored private inputs.

  Requirements:
  - Implement the P002 release plan.
  - Keep all persistent signing inputs in ignored repository files.
  - Supply secrets from the canonical private environment file.
  - Prepare native projects before release and verify their source identity.
  - Use the generic Gateway native build adapter for release artifacts.
  - Preserve mobile CalVer, build-number allocation, store identities, and native authentication configuration.
  - Keep local development commands available.

  Validation:
  - Start with failing release-boundary tests.
  - Verify missing inputs, stale preparation, interruption cleanup, and a relocated repository.
  - Run the native preparation targets, focused checks, and final CI.

  Implementation:
  - Added tracked production native inputs, Git selection checks, and source digest verification.
  - Added native JavaScript bundle checks and Docker context exclusions for private inputs.
  - Replaced the platform builders with the generic Gateway adapter.
  - Removed the obsolete application store publishers.
  - Kept mobile CalVer and the registered Android upload identity.
  - Added temporary Apple signing with cleanup after success, failure, and interruption.
  - Moved private signing and publication inputs into ignored repository files.

  Validation status:
  Native preparation, mobile checks, relocation tests, and signing cleanup tests passed.
  The actual Android key matched the registered upload certificate.
  The actual Apple certificate matched the selected App Store profile.
  Final CI passed, including 465 browser integration scenarios.
  Both source and native digest records matched an exported Git tree.

  Resolution:
  Completed the portable release source and its repository validation.
  Canonical signed builds, publication, and deployment remain separate operation checks.

  Changed files:
  `.gitattributes`, `.dockerignore`, `.gitignore`, `Makefile`, `README.md`,
  `.mprlab/deploy/resources.yml`, `clients/react-native/package*.json`,
  `mobile/app.config.js`, `mobile/metro.config.js`, `mobile/package*.json`,
  `mobile/plugins/withStoreBuild.cjs`, `mobile/scripts/`, `mobile/prepared/`, and `tests/mobile/`.


- [x] [I039] (P1) Standardize HTTP health at `/healthz`.
  Goal:
  Make `/healthz` the canonical health endpoint for the LoopAware API and
  static web origins. Use the endpoint for readiness without application requests.

  Requirements:
  - Keep unauthenticated `GET /healthz` on the API origin.
  - Publish a static `/healthz` resource for the GitHub Pages origin.
  - Return `200` only when each origin can serve its current application contract.
  - Return a non-success status when a required runtime dependency prevents API service.
  - Send `Cache-Control: no-store` on API and local health responses.
  - Use the GitHub Pages cache policy for production static health responses.
  - Keep each response free from credentials and internal state.
  - Do not call a paid provider or mutate application state during a probe.
  - Do not record a probe as application usage or an audit event.
  - Do not emit routine information-level request events for successful probes.
  - Keep failed probe evidence in container and deployment diagnostics.
  - Use `/healthz` for local Compose, runtime capability, and public health checks.
  - Set `start_interval: 1s` and `interval: 30s` for Docker probes.
  - Set a bounded `start_period` for the API startup contract.
  - Keep the selected manifest contract unchanged.

  Deliverables:
  - Update the API, static artifact, orchestration, manifest, documentation, and black-box tests.

  Validation:
  - Verify unauthenticated `GET /healthz` returns `200` on each origin.
  - Verify API and local health responses use `Cache-Control: no-store`.
  - Verify a required dependency failure returns a non-success API status without a provider call.
  - Verify the static publication artifact contains `/healthz`.
  - Verify Docker probes use the required startup and steady intervals.
  - Verify successful probes create no routine request events.
  - Verify failed probes retain diagnostic evidence.
  - Run `make ci`.

  Cache policy:
  The operator approved the GitHub Pages cache-policy exception on 2026-09-04.
  This exception applies only to production static health responses.
  API and local health responses still require `Cache-Control: no-store`.

  Resolution:
  Full `make ci` passed, including the security audit and 457 integration scenarios.
  Updated both vulnerable XML dependency resolutions within their declared ranges.
  The approved Pages cache exception removes the remaining contract blocker.


- [x] [I038] (P0) Use the permanent versionless selected application manifest.
  Goal:
  Use one selected application manifest contract without a schema number.
  Requirements:
  - Remove `schema_version` from `.mprlab/deploy/resources.yml`.
  - Require only `owner`, `release`, and `resources` at the manifest root.
  - Reject each numbered selected application manifest form.
  - Remove the obsolete app-owned mobile publication handler mapping.
  - Preserve independent schema contracts.
  Validation:
  - Run `make ci` after the last repository change.
  - Plan release through gateway commit `753c727` without production contact.
  Resolution:
  - The manifest preserves the SemVer release scheme without a schema number.
  - The compiled config-audit test rejects a `schema_version` field.
  - Gateway-owned store publication consumes sealed native artifacts without
    app-owned publication handlers in the selected manifest.
  - Final `make ci` passed all security, Go, mobile, client, race, and 457
    browser and API integration scenarios.
  - Gateway commit `753c72737cf44bdd526afca71570fc900d7e4ba9`
    planned app commit `1276dd63082b806627df4c637ef7ac54ed27f657` from
    disposable normal clones with 255 ok, 4 changed, and 0 failed tasks.

- [x] [I037] (P1) Define the issue tracker scope.
  Goal:
  `AGENTS.md` and `.mprlab/POLICY.md` define `.mprlab/ISSUES.md` as the tracker
  for repository changes.

  Requirements:
  - Define the tracker scope in `AGENTS.md` and `.mprlab/POLICY.md`.
  - Close issues after requested repository changes are completed and
    applicable validation passes.
  - Keep release, publication, deployment, and production availability outside
    issue completion conditions.
  - File a dependent issue when an operation finds necessary repository work.
  - Keep `.mprlab/issues-md-format.md` limited to format rules.

  Deliverables:
  - Updated the agent guide and policy for issue completion.

  Validation:
  - The scoped STE checks found no errors in the changed prose.
  - `git diff --check` passed.
  - The Governor check identified the explicit repository policy difference
    from its generic policy template.

- [x] [I036] (P1) Remove CodeQL from repository validation.
  Goal:
  Stop hosted CodeQL analysis so repository work is governed by the tracked
  issue queue and the canonical `test` check.

  Requirements:
  - Disable GitHub code-scanning default setup for this repository.
  - Keep `test` as the only required `master` status check.
  - Make the authenticated repository audit reject re-enabled CodeQL setup.
  - Preserve Dependabot, secret scanning, push protection, and the existing
    branch-protection contract.

  Deliverables:
  - Disabled hosted CodeQL and an aligned repository-owned audit and README.

  Validation:
  - Verify the live default-setup state, run `make github-security-audit`, and
    run document and shell checks.

  Resolution:
  - Disabled GitHub CodeQL default setup, made the authenticated repository
    audit reject re-enabled setup, and removed current CodeQL documentation and
    analyzer directives. Verified the live repository contract with
    `make github-security-audit`, shell syntax validation, and diff checks.

- [!] [I035] (P1) Adopt the schema-v3 sibling-gateway lifecycle.
  Goal:
  Make `.mprlab/deploy/resources.yml` the only production lifecycle declaration for LoopAware.

  Requirements:
  - Declare the backend, retained data, runtime capability, public route, health check, Pages site, npm package, mobile application, and TAuth tenant through current typed resources.
  - Keep private bytes in the ignored `.mprlab/deploy/.env` input and bind them only through `private_values`.
  - Remove app-owned Ansible, production Compose, release, publication, Pages activation, and deployment implementations.
  - Delegate the exact zero-argument `make release`, `make publish`, and `make deploy` phases to `../mprlab-gateway`.

  Validation:
  Run the full LoopAware CI gate and non-mutating gateway plans for all three lifecycle phases.

  Historical Resolution:
  Replaced the schema-1 dispatch stub with the complete schema-v3 resource graph
  and delegated the three production lifecycle targets to the exact sibling
  gateway. The original schema-v3 implementation introduced an EAS contract,
  advanced the npm client to `0.7.52`, excluded the private deployment input
  from Git and Docker contexts, and preserved local Compose plus mobile
  development, native identity, API-boundary, and config validation.

  Validation Results:
  The clean pre-change `make ci` baseline passed all 458 Playwright/API scenarios. Focused `make mobile-check`, `make config-audit`, and `go test ./cmd/configaudit` passed. Sealed gateway `plan-app-release`, `plan-app-publish`, and `plan-app-deploy` validation passed against the candidate committed bytes and a secret-free private-input fixture. Final `make ci` passed all Go, JavaScript, mobile, package, race, config-audit, and 458 Playwright/API scenarios after restoring the still-current local mobile invariants. Prepared the ignored mode-`0600` deployment input from the existing private LoopAware and TAuth values, verified the six exact nonempty bindings, and did not log secret bytes. No release, publication, or production deployment was run.

  Current Contract:
  B081 removes the EAS dependency introduced by the original schema-v3 change.
  Expo remains the local native-project generator; signed IPA/AAB construction
  and direct store publication are repository-owned local operations.

  Changed Files:
  `.dockerignore`, `.github/workflows/ci.yml`, `.gitignore`, `.mprlab/ISSUES.md`, `.mprlab/deploy/resources.yml`, `.mprlab/deploy/ansible/**`, `.mprlab/deploy/docker-compose.yml`, `CHANGELOG.md`, `Makefile`, `README.md`, `clients/react-native/package.json`, `clients/react-native/package-lock.json`, `cmd/configaudit/main.go`, `configs/.env.loopaware.example`, `configs/.env.loopaware.computercat.example`, `mobile/eas.json`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/scripts/validate-mobile-config.mjs`, removed mobile production build/publish scripts, and removed app-owned lifecycle scripts under `scripts/` and `scripts/release/`.

- [x] [I034] (P1) Declare LoopAware's TAuth tenant requirements in the app-owned deployment manifest.
  ### Summary
  Keep stable tenant identity, hosted origin, native redirect metadata, cookie names, and provider references in .mprlab/deploy/resources.yml; credential values, shared TTLs, and server policy remain gateway-owned.
  ### Deliverables
  - Add one canonical tauth_tenant resource.
  - Prove gateway fleet assembly and generic TAuth doctor validation succeed.
  ### Resolution
  Added the canonical app-owned `tauth_tenant` declaration. The gateway assembled the 13-tenant fleet, the generic TAuth doctor accepted it with zero errors, and—after removing the stale Compose stack left by an earlier timeout-killed test run—`make ci` passed all 455 browser scenarios plus the full Go, mobile, integration, and release-contract suite.
- [x] [I001] (P1) Add a public SEO resources cluster.
  ### Summary
  LoopAware needs a deliberate set of crawlable, internally linked public resource pages that advertise distinct product surfaces without creating hidden doorway pages or thin near-duplicate pages.
  ### Deliverables
  - Add a `/resources` index that links to focused public pages.
  - Add focused pages for feedback, subscribers, analytics, LA Sentry, self-hosting, SaaS, agencies, and lightweight analytics use cases.
  - Keep every crawlable page canonical, indexable, and linked from at least one other public resource page.
  - Update `robots.txt`, `sitemap.xml`, README public-page docs, and black-box SEO coverage.
  ### Resolution
  Added a crawlable `/resources` hub and eight focused resource pages for feedback widgets, subscriber capture, privacy-first analytics, lightweight analytics, LA Sentry monitoring, self-hosted feedback, SaaS feedback, and agency client sites. Each page has crawl-friendly metadata, canonical URLs, structured data, and internal links within the resource cluster while leaving the main login surface unlinked. Updated `robots.txt`, `sitemap.xml`, README documentation, and black-box SEO coverage. Validation passed with `git diff --check`, `make test-integration-all`, Browser checks for `/resources` and `/resources/la-sentry-monitoring`, and final `make ci`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `tests/specs/seo-public-pages.spec.js`, `web/robots.txt`, `web/sitemap.xml`, `web/resources/index.html`, `web/resources/styles.css`, `web/resources/feedback-widget/index.html`, `web/resources/subscriber-capture/index.html`, `web/resources/privacy-first-analytics/index.html`, `web/resources/lightweight-analytics/index.html`, `web/resources/la-sentry-monitoring/index.html`, `web/resources/self-hosted-feedback/index.html`, `web/resources/saas-feedback/index.html`, `web/resources/agency-client-sites/index.html`.
- [x] [I002] (P1) Tighten visitor-location edge geo inference and aggregation.
  ### Summary
  Review found that country-only edge geo is dropped when the country is not in LoopAware's small country-anchor map, and the locations endpoint now scans every matching visit row before aggregating in Go.
  ### Deliverables
  - Preserve country-only edge geo as the strongest available signal even when the country lacks a local centroid.
  - Group raw location signal tuples in SQL and apply inferred-location aggregation by grouped counts.
  - Add focused regression coverage for unmapped country-only edge geo.
  ### Resolution
  Preserved country-only edge geo for unmapped ISO countries by keeping it as an edge_geo location with a shared unmapped-country anchor instead of falling back to timezone or locale. Changed the locations query to group raw signal tuples with COUNT(*) before inference, so aggregation no longer scans one inferred row per visit. Added regression coverage for unmapped country-only CloudFront geo. Validation passed with `go test ./internal/api -run 'TestDatabaseSiteStatisticsProviderLocationDistribution|TestLocationDistributionHelperFunctions'`, `make test-unit`, `make lint-js`, and `make ci` including 405 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `internal/api/site_stats.go`, `internal/api/site_stats_additional_test.go`.
- [x] [I003] (P1) Improve visitor-location confidence with edge geo signals.
  ### Summary
  The Locations map now uses timezone, locale, network, and unknown signals, but timezone and locale alone are still weak location proxies. When LoopAware runs behind an edge or reverse proxy that supplies geo headers, the collector should preserve that signal and the analysis layer should report confidence.
  ### Deliverables
  - Collect supported edge geo headers into visit records.
  - Prefer edge geo over timezone/locale when inferring visitor location and expose country, region, city, and confidence metadata.
  - Include the stronger location signal in API responses, dashboard map metadata, CSV export, traffic report emails, docs, and tests.
  ### Resolution
  Added trusted edge geo collection for Cloudflare, Vercel, and CloudFront visit requests, storing source, country, region, city, and coordinates on visit records. Location inference now prefers edge geo over timezone, locale, and local-network fallbacks, exposes country/region/city/confidence metadata in the locations API, dashboard map DOM, CSV export, and traffic report emails, and documents the stronger signal path. Validation passed with `make test-unit`, `make lint-js`, `make test-integration-api`, `make test-integration`, and final `make ci` including 405 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `README.md`, `internal/model/visit.go`, `internal/model/visit_test.go`, `internal/api/admin.go`, `internal/api/admin_test.go`, `internal/api/site_stats.go`, `internal/api/site_stats_additional_test.go`, `internal/api/templates/traffic_report_email.txt`, `internal/api/traffic_report_schedule_test.go`, `internal/api/visit_collector.go`, `internal/api/visit_collector_additional_test.go`, `tests/helpers/api.js`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`.
- [x] [I004] (P1) Replace visitor timezone reporting with inferred locations.
  ### Summary
  The selected-site Traffic map currently presents browser timezones as the reporting dimension, but the useful operator question is visitor location. Timezones should become one signal among several, alongside browser locale and local-network/unknown fallbacks.
  ### Deliverables
  - Supersede the selected-site Timezones segment with Locations.
  - Collect browser locale during traffic collection and infer one visitor-location point from timezone, locale, network, or unknown signals.
  - Replace the `/visits/timezones` API contract with `/visits/locations`; no compatibility alias is required.
  - Update dashboard, traffic report email, CSV export, docs, and black-box coverage for the location contract.
  ### Resolution
  Superseded the selected-site Timezones surface with Locations and replaced the traffic API contract with `/api/sites/:id/visits/locations`, with no old `/visits/timezones` route alias. The traffic pixel and public collector now store browser locale, location distribution infers one point per visit from timezone, locale, local network, or unknown signals, and the dashboard map exposes label/source/signal metadata. CSV export and traffic report emails now include inferred location details, docs describe the new endpoint and collection signals, and the active world-map generator/check was renamed to location terminology. Validation passed with baseline `make ci`, `make test-unit`, `make lint-js`, `make test-integration-api`, `make test-integration`, and final `make ci` with 404 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `README.md`, `Makefile`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/model/visit.go`, `internal/model/visit_test.go`, `internal/api/admin.go`, `internal/api/admin_helpers_test.go`, `internal/api/admin_test.go`, `internal/api/site_stats.go`, `internal/api/site_stats_additional_test.go`, `internal/api/templates/traffic_report_email.txt`, `internal/api/traffic_report_schedule.go`, `internal/api/traffic_report_schedule_test.go`, `internal/api/visit_collector.go`, `internal/api/visit_collector_additional_test.go`, `tests/helpers/api.js`, `tests/package.json`, `tests/scripts/generate-location-world-map.mjs`, `tests/scripts/generate-timezone-world-map.mjs`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`, `web/pixel.js`.
- [x] [I005] (P1) Add selected-site Traffic intervals and CSV export.
  ### Summary
  The selected-site Traffic card always shows all-time totals and does not offer a direct export for the traffic data operators are reviewing.
  ### Deliverables
  - Add a Traffic interval selector with 1 day, 30 days, and All options.
  - Apply the selected interval to the selected-site traffic totals, trend, pages, sources, engagement, devices, and timezones.
  - Add an authenticated selected-site Traffic CSV download using the selected interval.
  - Add black-box API and dashboard coverage for interval filtering and CSV export.
  ### Resolution
  Added selected-site Traffic interval controls for 1 day, 30 days, and All, applied the interval to selected-site traffic endpoints and dashboard refreshes, and added authenticated CSV export with formula-safe cells. Added black-box API and dashboard coverage for interval filtering, CSV export, and labels. `make test-unit` and `make ci` pass.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `README.md`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/admin.go`, `internal/api/site_stats.go`, `internal/api/admin_helpers_test.go`, `internal/api/admin_test.go`, `internal/api/site_stats_additional_test.go`, `internal/api/traffic_report_schedule_test.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`.
- [x] [I006] (P1) Replace duplicate timezone views with a visit-density map.
  ### Summary
  The selected-site Traffic tab rendered timezone distribution twice as a bar chart and a table. Operators need one map view where higher visit counts appear as larger bubbles.
  ### Deliverables
  - Replace the timezone bar chart/table pair with a single map view.
  - Render timezone visit counts as map bubbles whose radius scales with visits.
  - Preserve empty and error states in the new map container.
  - Add black-box dashboard coverage for map rendering and bubble sizing.
  ### Resolution
  Replaced the duplicate timezone chart/table surface with an SVG timezone map backed by the existing `/visits/timezones` API response. The renderer uses known IANA timezone anchors plus region-based placement for unsupported zones, labels each bubble, exposes accessible SVG titles, and scales bubble radius by visit count. Updated dashboard traffic coverage to assert visible map bubbles, proportional sizing, placeholder text, and fetch failure text. Validation passed with `make lint-js`, `npm --prefix tests run test -- specs/dashboard-traffic.spec.js`, and `npm --prefix tests run test -- specs/dashboard-elements.spec.js`.
  Final validation passed with `make ci` on 2026-06-08, including 393 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/dashboard-elements.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I007] (P1) Replace duplicate device views with an icon row graph.
  ### Summary
  The selected-site Traffic tab rendered device distribution twice as a bar chart and a table. Operators need one device row graph where each row shows a device icon and the visit count.
  ### Deliverables
  - Remove the device distribution table so the Devices section has one view.
  - Render each device row with a device icon, label, proportional bar, and visit count.
  - Preserve empty and error states in the device row graph container.
  - Add black-box dashboard coverage for the singular device row graph.
  ### Resolution
  Replaced the duplicate device chart/table surface with a single row graph in `#device-types-chart`. Each row now renders a desktop, tablet, or mobile SVG icon, a device label, a proportional bar, and the visible visit count. Updated dashboard traffic coverage to assert device rows, icons, counts, placeholder text, and fetch failure text. Validation passed with `make lint-js` and `npm --prefix tests run test -- specs/dashboard-traffic.spec.js specs/dashboard-elements.spec.js`.
  Final validation passed with `make ci` on 2026-06-08, including 393 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I008] (P1) Replace duplicate top-pages views with a ranked path row graph.
  ### Summary
  The selected-site Traffic tab rendered path data twice as a bar chart and a table. Operators need one path view that ranks pages and keeps the visit count visible.
  ### Deliverables
  - Remove the duplicate Top pages table so the section has one view.
  - Render each path row with rank, a page icon, the path, a proportional bar, and the visit count.
  - Preserve empty and error states in the path row graph container.
  - Add black-box dashboard coverage for the singular path row graph.
  ### Resolution
  Replaced the duplicate Top pages chart/table surface with a single ranked row graph in `#top-pages-chart`. Each row now renders rank, an inline page SVG icon, a path label, a proportional bar, and the visible visit count. Updated dashboard traffic coverage to assert path rows, icons, ranks, counts, placeholder text, and stats failure text, and updated the shell element coverage for the removed table body. Validation passed with `make lint-js`, `npm --prefix tests run test -- specs/dashboard-traffic.spec.js specs/dashboard-elements.spec.js`, and `make ci` with 393 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/dashboard-elements.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I009] (P1) Rename selected-site traffic breakdown section headings.
  ### Summary
  The selected-site Traffic tab should use parallel section labels under the total visits graph: Pages, Devices, and Timezones.
  ### Deliverables
  - Rename the Top pages heading to Pages.
  - Rename the Timezone map heading to Timezones.
  - Preserve the Devices heading and add black-box coverage for all three section labels.
  ### Resolution
  Renamed the selected-site traffic breakdown headings to Pages, Devices, and Timezones, added stable heading IDs, and covered those labels in the dashboard shell and label specs. Validation passed with `make lint-js` and `make ci` with 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-elements.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I010] (P1) Clean up the selected-site timezone map visual treatment.
  ### Summary
  The first timezone map used crude land shapes and oversized labels, making the selected-site Timezones section look unpolished.
  ### Deliverables
  - Remove the fake continent shapes from the timezone map.
  - Use a cleaner map surface with smaller proportional bubbles.
  - Move timezone labels into readable pills with connector lines.
  - Add black-box coverage for the cleaned-up map contract.
  ### Resolution
  Reworked the timezone map into a restrained coordinate map with subtle grid lines, capped bubbles, connector lines, and label pills. Removed the faux land paths entirely and updated dashboard traffic coverage to assert the cleaner map structure and bubble sizing. Validation passed with `make lint-js`, `npm --prefix tests run test -- specs/dashboard-traffic.spec.js`, and `make ci` with 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I011] (P1) Render the Timezones bubble graph on a real world map.
  ### Summary
  The cleaned timezone map was visually restrained but no longer looked like a real map, so the Timezones section lost the geographic context required for a map-based bubble graph.
  ### Deliverables
  - Add a recognizable world land outline behind the timezone bubbles.
  - Keep the proportional visit bubbles and readable labels on top of the map.
  - Align timezone coordinates to the same projection used by the land outline.
  - Add dashboard coverage requiring the world land layer.
  ### Resolution
  Added a static simplified Natural Earth world land outline behind the Timezones bubbles, aligned the timezone projection to the same centered equirectangular map, and kept the capped visit bubbles plus readable label pills on top. Updated dashboard traffic coverage to require the world land layer. Validation passed with `make lint-js`, `npm --prefix tests run test -- specs/dashboard-traffic.spec.js`, and `make ci` with 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I012] (P1) Prove Timezones bubbles use real geographic placement.
  ### Summary
  The Timezones bubble graph must be an actual world map, with circles placed from each timezone's latitude and longitude rather than arbitrary dashboard layout positions.
  ### Deliverables
  - Expose the world-map source and projection on the rendered SVG.
  - Store each bubble's source latitude and longitude in the rendered circle.
  - Add black-box dashboard coverage asserting known timezone bubbles render at their expected projected coordinates.
  ### Resolution
  Exposed the Timezones SVG as a Natural Earth 110m equirectangular world map, stored each rendered bubble's source latitude and longitude, and expanded dashboard coverage to assert New York and London bubbles land at their expected projected coordinates. Validation passed with `make lint-js`, `npm --prefix tests run test -- specs/dashboard-traffic.spec.js`, and `make ci` with 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I013] (P1) Back the Timezones world map with supported geo tooling.
  ### Summary
  The Timezones map should not rely on an opaque hand-edited SVG path. The land outline needs a reproducible source using maintained geospatial packages while keeping the dashboard runtime simple.
  ### Deliverables
  - Generate the Natural Earth world land path from `world-atlas` through `topojson-client` and D3's equirectangular projection.
  - Keep the generated path embedded in the dashboard HTML so the browser does not need a runtime map library or bundler.
  - Add a CI-enforced check that fails when the embedded path drifts from the generator output.
  - Preserve black-box dashboard coverage for the rendered map source, projection, bubbles, and geographic coordinates.
  ### Resolution
  Added `tests/scripts/generate-timezone-world-map.mjs`, which converts `world-atlas` Natural Earth `land-110m` TopoJSON to the dashboard SVG path through `topojson-client` and D3's equirectangular projection. The embedded land path is now marked as generated, and `make lint-js` runs `npm --prefix tests run check:timezone-map` so CI fails if the checked-in path drifts from the generator. Dashboard coverage still asserts the rendered map source, projection, bubble sizes, and projected New York/London coordinates. Validation passed with `make lint-js`, `env LOOPAWARE_BASE_URL=http://localhost:8090 npm --prefix tests run test -- specs/dashboard-traffic.spec.js`, and `make ci` with 396 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `Makefile`, `tests/package.json`, `tests/package-lock.json`, `tests/scripts/generate-timezone-world-map.mjs`, `web/app/index.html`, `.mprlab/ISSUES.md`.
- [x] [I014] (P1) Differentiate tablet and mobile device icons in the Devices row graph.
  ### Summary
  The Devices row graph uses tablet and mobile icons with similar narrow outlines, so operators cannot quickly distinguish the two rows.
  ### Deliverables
  - Render tablet as a clearly wider slate icon.
  - Render mobile as a narrow phone icon with distinct phone details.
  - Keep desktop as a monitor icon.
  - Add dashboard coverage proving all three device icon shapes are distinct.
  ### Resolution
  Rendered mobile as a narrow phone, tablet as a landscape slate, and desktop as a monitor. Expanded the dashboard traffic spec to seed mobile, tablet, and desktop visits and assert each rendered icon frame has distinct dimensions. Focused validation passed with `make lint-js` and `env LOOPAWARE_BASE_URL=http://localhost:8090 npm --prefix tests run test -- specs/dashboard-traffic.spec.js`. Full completion-gate validation later passed on the same branch with `make ci` and 396 Playwright/API integration specs, so the earlier transient integration blocker is no longer active.
  ### Changed Files
  `PLAN.md`, `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I015] (P1) Mark X-axis time labels on traffic trend charts.
  ### Summary
  Traffic trend charts expose the count scale, but the horizontal axis is still unlabeled, so operators cannot tell which days the plotted points represent.
  ### Deliverables
  - Add visible time labels to the shared trend chart renderer.
  - Keep selected-site and all-sites traffic trend charts visually consistent.
  - Add black-box dashboard coverage proving rendered trend charts expose the X-axis time labels.
  ### Resolution
  Added first/middle/last date tick marks and UTC-formatted date labels to the shared traffic trend SVG renderer used by selected-site and all-sites traffic charts. Updated dashboard traffic browser coverage to assert the visible X-axis labels for the selected-site 7-day trend and the all-sites 30-day report trend. `make ci` passed with 384 integration tests.
  ### Changed Files
  `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I016] (P1) Show count scales on traffic trend charts.
  ### Summary
  Traffic trend charts currently show only line shape, so operators cannot read the visit-count scale from the graph itself.
  ### Deliverables
  - Add visible count-scale labels and grid references to the shared trend chart renderer.
  - Keep selected-site and all-sites traffic trend charts visually consistent.
  - Add black-box dashboard coverage proving the rendered charts expose the count scale.
  ### Resolution
  Added visible y-axis count labels, grid lines, and the `Visits / visitors` unit label to the shared trend chart SVG renderer used by selected-site and all-sites traffic views. Updated black-box dashboard traffic coverage to assert the rendered SVG exposes the scale labels through the SVG text nodes. Focused `dashboard-traffic.spec.js` coverage and full `make ci` passed after the SVG text assertion fix.
  ### Changed Files
  `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I017] (P1) Add graphical and portfolio traffic reporting.
  ### Summary
  Traffic reporting currently exposes numeric per-site metrics. Operators need visual trend/breakdown graphics and an all-sites report that summarizes the sites they own.
  ### Deliverables
  - Add dashboard graphics for selected-site traffic trends, attribution, engagement, device, and timezone metrics using existing traffic reporting APIs.
  - Add an authenticated all-sites traffic reporting API scoped to the current user's owned/created sites.
  - Add an all-sites dashboard reporting mode that summarizes portfolio totals, trend, top pages, and per-site rows.
  - Add portfolio traffic report scheduling and test-report endpoints without overloading per-site schedules.
  - Add black-box API and dashboard coverage for the new reporting surfaces.
  ### Resolution
  Added native dashboard graphics for selected-site traffic trends, top pages, attribution, engagement, device, and timezone reporting. Added an authenticated all-sites traffic report API scoped to the current user's owned/created sites, portfolio dashboard mode, portfolio report scheduling, and portfolio test-report delivery. Added black-box API and browser coverage for the graphical and portfolio reporting surfaces, and verified `make ci` passes.
  ### Changed Files
  `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/templates/portfolio_traffic_report_email.txt`, `internal/api/traffic_report_schedule.go`, `internal/model/traffic_report_schedule.go`, `internal/storage/database.go`, `tests/helpers/api.js`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`.
- [x] [I018] (P1) Move all-sites traffic reporting entry into settings.
  ### Summary
  The Traffic tab is scoped to the selected site, so placing an all-sites report toggle inside that tab makes the reporting scope ambiguous.
  ### Deliverables
  - Remove the selected-site/all-sites scope selector from the Traffic report card.
  - Add a Settings entry point that opens all-sites traffic reporting as a distinct global surface.
  - Keep direct Traffic tab navigation scoped to the selected site.
  - Rename portfolio-facing copy from properties to sites.
  - Add black-box dashboard coverage for the new entry point.
  ### Resolution
  Removed the selected-site/all-sites scope selector from the Traffic report card. Added a Reports section in Account Settings with an All sites traffic entry point that opens the portfolio reporting surface, while direct Traffic tab navigation resets to selected-site reporting. Updated portfolio UI and email copy to use sites instead of properties, added black-box dashboard coverage for the Settings entry point and selected-site return path, and verified `make ci` passes.
  ### Changed Files
  `web/app/index.html`, `internal/api/templates/portfolio_traffic_report_email.txt`, `internal/model/traffic_report_schedule.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I019] (P1) Split all-sites traffic into a separate dashboard view.
  ### Summary
  The all-sites traffic surface is still rendered inside the selected-site dashboard column, so the user can see portfolio metrics while the page still appears to be scoped to one selected site.
  ### Deliverables
  - Add a distinct all-sites traffic screen outside the selected-site account/site layout.
  - Keep the selected-site Traffic tab focused only on one site's widget, report schedule, and analytics.
  - Move all-sites report scheduling, totals, trend, top pages, and site table into the separate screen.
  - Preserve the Settings entry point and add a clear return path to the site dashboard.
  - Add black-box dashboard coverage proving the selected-site workspace is hidden in the all-sites screen.
  ### Resolution
  Added a separate all-sites traffic dashboard view that hides the selected-site account/site workspace. Moved all-sites report scheduling, totals, trend chart, top pages, and per-site table into that screen with an independent back path to the selected-site Traffic tab. Removed the all-sites table and portfolio mode from the selected-site Traffic cards. Added dashboard coverage for the Settings entry point, hidden site workspace, all-sites schedule autosave, and return path. `make ci` passed.
  ### Changed Files
  `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I020] (P1) Introduce global report-library visual language.
  ### Summary
  The global reporting page needs a durable visual model for multiple reports. Operators should be able to select or create report definitions and choose which sites belong to each report, without changing the selected-site Traffic tab.
  ### Deliverables
  - Rework the global reporting page into a report library with a saved-report list and selected-report detail.
  - Add create-report controls on the global page.
  - Add included-sites selection controls on the global page.
  - Keep the selected-site Traffic tab unchanged and isolated from global reporting state.
  - Add dashboard coverage for creating/selecting multiple global reports and changing included sites.
  ### Resolution
  Reworked the global all-sites traffic screen into a report-library surface with a saved-report rail, selected-report detail, editable custom report names, and included-site selection controls. Kept the selected-site Traffic tab isolated from global reporting state. The default all-sites report remains tied to the existing portfolio schedule, while custom report definitions can scope the preview table to selected sites. Added dashboard coverage for creating a custom report, renaming it, changing included sites, preserving the default all-sites schedule behavior, and returning to the selected-site Traffic tab. `make ci` passed.
  ### Changed Files
  `web/app/index.html`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `.mprlab/ISSUES.md`.
- [x] [I021] (P1) Persist scoped global traffic report definitions.
  ### Summary
  The global reporting page can create and edit report definitions visually, but custom reports are still local UI state. Operators need saved report definitions whose included sites drive portfolio previews and scheduled/test report delivery.
  ### Deliverables
  - Add persisted custom global traffic report definitions scoped to the current user.
  - Add persisted included-site membership for each custom report.
  - Add authenticated APIs to list, create, and update custom global report definitions.
  - Scope portfolio report data, schedules, and test report delivery by report definition.
  - Keep the implicit all-sites report available as the default global report.
  - Add API and dashboard coverage for persistence, site scoping, and report-specific schedules.
  ### Resolution
  Added persisted portfolio traffic report definitions and included-site membership. Added authenticated list/create/update APIs, scoped portfolio report previews by `report_id`, and made portfolio schedules and test-report delivery report-specific while keeping the implicit all-sites report as the default. Rewired the global reporting page to load and save report definitions through the API instead of local storage. Added black-box API and dashboard coverage for persistence, scoped site membership, and separate default/custom schedules. `make ci` passed.
  ### Changed Files
  `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/templates/portfolio_traffic_report_email.txt`, `internal/api/traffic_report_schedule.go`, `internal/model/portfolio_traffic_report.go`, `internal/model/traffic_report_schedule.go`, `internal/storage/database.go`, `tests/helpers/api.js`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`, `.mprlab/ISSUES.md`.
- [x] [I022] (P1) Move the account card into Account Settings.
  ### Summary
  The dashboard side column should stay focused on site selection. Account identity belongs in the existing Account Settings modal.
  ### Deliverables
  - Move the avatar, email, and role card into Account Settings.
  - Remove the account card from the dashboard side column so only Sites remains there.
  - Preserve the existing account hydration path from `/api/me`.
  - Add black-box dashboard coverage for the new placement.
  ### Resolution
  Moved the account card into Account Settings while preserving the existing `/api/me` hydration IDs. Removed the account card from the dashboard side column so the side column contains only Sites. Updated dashboard readiness helpers for hidden modal account fields, added black-box coverage for the modal account card and side-column layout, and verified `make ci` passes.
  ### Changed Files
  `web/app/index.html`, `tests/helpers/fixtures.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-layout.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `tests/specs/dashboard-user-menu.spec.js`, `tests/specs/logout-hardening.spec.js`, `README.md`, `.mprlab/ISSUES.md`.
- [ ] [I023] (P1) {I078} Separate site data from site settings in the web dashboard.
  Original request: Consider a design of a current accordion design of different surfaces. We may want to have a better split out.
  Evidence: Each site tab shows the Site details form and a collector snippet above its data. In the December 7, 2026 review, the first traffic metric started 1,181 pixels down at 1280 × 860 and 2,167 pixels down at 390 × 844.
  Requirements: Move Site details, install snippets, Team, and Alerts & email reports into a site Settings area. Open each site tab on its data. Replace the stacked site list with a compact site switcher on narrow screens.
  Validation: Browser tests at desktop and 390-pixel widths confirm that each tab's first metric or list appears in the first screen and that settings edits keep automatic persistence.
- [x] [I024] (P1) Keep production deploy revision selection automatic.
  ### Summary
  The deploy flow should not ask operators to name or select a revision for Pages/backend deployment. The release workflow owns tagging; deploy consumes the release tag at repository `HEAD`.
  ### Resolution
  Removed the deploy wrapper's manual `--tag` option and `DEPLOY_TAG` override. `make deploy` now derives the v* release tag from `HEAD` when Pages or image verification needs it, and otherwise tells the operator to run the release flow before deploy. Gateway Ansible owns Pages dispatch from the app manifest. Validation passed with `bash -n scripts/deploy.sh`, the deploy no-op dry run, `git diff --check`, and `timeout -k 1200s -s SIGKILL 1200s make ci`.
- [x] [I025] (P1) Advertise LA Sentry on the public landing page.
  ### Summary
  The public landing page currently presents feedback, subscriber capture, and traffic analytics, but omits LA Sentry even though it is now a first-class developer monitoring surface.
  ### Deliverables
  - Update landing-page metadata and visible copy to include LA Sentry developer error monitoring.
  - Add LA Sentry as a first-class feature card alongside the other embeddable surfaces.
  - Update public-page tests that assert landing-page copy.
  ### Resolution
  Updated `/login` landing metadata, hero copy, feature grid, and setup copy to advertise LA Sentry as a first-class developer monitoring surface; updated public-page and auth-state tests; verified `make ci` passes.
- [x] [I026] (P1) Consolidate LA Sentry client discovery under `clients/`.
  ### Summary
  Make the first-party LA Sentry clients discoverable from a dedicated `clients/` entrypoint instead of requiring readers to know that Go, Python, and browser surfaces live in different runtime-oriented folders.
  ### Deliverables
  - Add a client index under `clients/` for Go, Python, and browser usage.
  - Move the Go client implementation under `clients/` so client-facing SDKs live outside the server package namespace.
  - Document why the browser harness remains served from `web/la-sentry.js`.
  - Update repo docs and integration fixtures to prefer the dedicated client locations.
  ### Resolution
  Added `clients/README.md` as the LA Sentry client index, moved the Go client implementation to `clients/go/lasentry`, removed the legacy `pkg/lasentry` package so SDKs are exposed only from `clients/`, added browser and Go client docs under `clients/`, updated README references and the Go integration fixture, and verified `make ci` passes.
- [ ] [I027] (P1) Replace placeholder-only inputs with labeled fields in the static frontend.
  Added `clients/README.md` as the LA Sentry client index, moved the Go client implementation to `clients/go/lasentry` with a `pkg/lasentry` compatibility package, added browser and Go client docs under `clients/`, updated README references and the Go integration fixture, and verified `make ci` passes.
- [ ] [I028] (P1) Replace placeholder-only inputs with labeled fields in the static frontend.
  ### Summary
  Remove placeholder-only UX in the dashboard, widget, and subscribe flows and use explicit labels with specific copy.
  ### Deliverables
  - Update `web/app` pages plus `web/widget.js` and `web/subscribe.js` to render labeled inputs.
  - Remove placeholder text where it is the only accessible label or instruction.
  - Keep draft and empty-state copy specific.
  - Add or update black-box browser coverage for the changed static frontend flows.
  ### Legacy Ref
  - Migrated from `issues.md` issue `LA-426`.
- [x] [I029] (P1) Add distinct SEO resource pages for supported LoopAware workflows.
  ### Summary
  The current public resource cluster covers core product surfaces but omits supported workflows that have distinct setup, objections, examples, and conversion paths: mobile feedback, uptime monitoring, traffic report emails, and server-side error capture.
  ### Deliverables
  - Add crawlable resource pages for the four supported workflows without unsupported proof claims or doorway variants.
  - Link the new pages from `/resources` and related resource pages where relevant.
  - Add the new canonical URLs to `web/sitemap.xml`.
  - Update SEO integration coverage for the expanded resource cluster.
  ### Resolution
  Added four repo-grounded resource pages for mobile app feedback, uptime monitoring, traffic report emails, and server-side error capture. Updated `/resources` metadata, structured data, and cards, added internal links from adjacent resource pages, extended `web/sitemap.xml`, and expanded SEO public-page coverage to verify every canonical resource URL. Validation passed with `make lint` and `make ci` with 444 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/specs/seo-public-pages.spec.js`, `web/resources/index.html`, `web/resources/mobile-app-feedback/index.html`, `web/resources/uptime-monitoring/index.html`, `web/resources/traffic-report-emails/index.html`, `web/resources/server-side-error-capture/index.html`, `web/resources/agency-client-sites/index.html`, `web/resources/feedback-widget/index.html`, `web/resources/la-sentry-monitoring/index.html`, `web/resources/lightweight-analytics/index.html`, `web/resources/privacy-first-analytics/index.html`, `web/resources/saas-feedback/index.html`, `web/resources/self-hosted-feedback/index.html`, `web/sitemap.xml`.
- [x] [I030] (P1) Expand the SEO resource cluster with deeper supported use-case pages.
  ### Summary
  The resource cluster can cover more supported LoopAware workflows without creating doorway pages by drilling into concrete setup decisions, operator workflows, reporting views, team access, uptime safety, and LA Sentry triage surfaces that already exist in the product.
  ### Deliverables
  - Add at least 20 crawlable resource pages for distinct supported workflows, not keyword-only variants.
  - Link the new pages from `/resources` and adjacent pages through useful internal paths.
  - Add the new canonical URLs to `web/sitemap.xml`.
  - Update SEO integration coverage for the expanded resource cluster.
  ### Resolution
  Added 20 repo-grounded resource pages covering multi-origin feedback, widget appearance, sentiment-only feedback, source context, subscriber confirmation and export, inline subscribe forms, traffic CSV export, top pages, attribution, device and location reporting, bot-filtered analytics, no-JavaScript traffic fallback, portfolio reports, team access, owner/admin site management, favicon refresh notifications, browser error capture, and LA Sentry issue triage. Updated the `/resources` index metadata, structured data, and cards, added all new canonical URLs to `web/sitemap.xml`, and expanded SEO public-page coverage. Validation passed with `git diff --check`, `make lint`, and `make ci` with 444 Playwright/API integration specs. Review follow-up corrected the no-JavaScript traffic pixel example to use the real absolute `/public/visits` endpoint instead of a nonexistent root-relative `/public/visits/pixel` path, with SEO coverage locking that contract. A second review follow-up corrected the inline subscribe forms example to use the hosted `https://loopaware.mprlab.com/subscribe.js` script instead of a root-relative customer-origin script, with SEO coverage for that contract.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/specs/seo-public-pages.spec.js`, `web/resources/index.html`, `web/sitemap.xml`, `web/resources/multi-origin-feedback/index.html`, `web/resources/widget-appearance-controls/index.html`, `web/resources/sentiment-only-feedback/index.html`, `web/resources/feedback-source-context/index.html`, `web/resources/subscriber-confirmation-flow/index.html`, `web/resources/subscriber-csv-export/index.html`, `web/resources/inline-subscribe-forms/index.html`, `web/resources/traffic-csv-export/index.html`, `web/resources/top-pages-reporting/index.html`, `web/resources/traffic-attribution-breakdown/index.html`, `web/resources/visitor-device-breakdown/index.html`, `web/resources/visitor-location-signals/index.html`, `web/resources/bot-filtered-analytics/index.html`, `web/resources/no-javascript-traffic-pixel/index.html`, `web/resources/portfolio-traffic-reports/index.html`, `web/resources/team-member-site-access/index.html`, `web/resources/owner-admin-site-management/index.html`, `web/resources/favicon-refresh-notifications/index.html`, `web/resources/browser-error-capture/index.html`, `web/resources/sentry-issue-triage/index.html`.
- [x] [I031] (P1) Make resource pages part of the public site shell.
  ### Summary
  The `/resources` page cluster uses a separate hand-rolled header, footer, typography, and color system, so it reads as an appended microsite rather than a first-class LoopAware public page.
  ### Deliverables
  - Use the same shared public `mpr-header` and `mpr-footer` shell as `/login`, `/pricing`, `/privacy`, and `/terms`.
  - Keep resource pages inside the same dark/light public theme and flex header/content/footer layout.
  - Preserve crawlable resource content, canonical metadata, and internal resource links.
  - Add black-box coverage proving `/resources` participates in the public auth/chrome surface without direct Google Identity loading.
  ### Resolution
  Rebuilt all 33 `/resources` pages on the shared public page shell with `mpr-header`, `mpr-footer`, MPR UI assets, Bootstrap runtime, the LoopAware public favicon, shared public auth handling, and a resource theme bridge that keeps dark/light theme state aligned with the public landing pages. Restyled the resource cluster with the LoopAware public dark/light palette, static footer rendering for long resource pages, responsive header/footer overrides, and mobile overflow fixes while preserving all crawlable resource content, canonical metadata, structured data, and internal links. Added public-page coverage so `/resources` now participates in auth redirect, CDN asset, Google Identity delegation, brand-link, footer utility, and SEO shell checks. Follow-up removed all added public header utility links, keeping Resources only as a footer utility before Pricing and leaving the public header to brand plus auth controls. Validation passed with `git diff --check`, `make lint`, focused compose-backed `seo-public-pages` and `header-auth-state` Playwright specs with 85 passing tests, compose-backed visual/header metrics confirming `390px` mobile `scrollWidth`, static rendered footer, 33 resource cards, no header utility links, and footer order `Terms of Service`, `Resources`, `Pricing`, plus final `make ci` with 454 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `tests/specs/header-auth-state.spec.js`, `tests/specs/seo-public-pages.spec.js`, `web/login/index.html`, `web/pricing/index.html`, `web/privacy/index.html`, `web/terms/index.html`, `web/resources/styles.css`, `web/resources/public-theme.js`, `web/resources/agency-client-sites/index.html`, `web/resources/bot-filtered-analytics/index.html`, `web/resources/browser-error-capture/index.html`, `web/resources/favicon-refresh-notifications/index.html`, `web/resources/feedback-source-context/index.html`, `web/resources/feedback-widget/index.html`, `web/resources/index.html`, `web/resources/inline-subscribe-forms/index.html`, `web/resources/la-sentry-monitoring/index.html`, `web/resources/lightweight-analytics/index.html`, `web/resources/mobile-app-feedback/index.html`, `web/resources/multi-origin-feedback/index.html`, `web/resources/no-javascript-traffic-pixel/index.html`, `web/resources/owner-admin-site-management/index.html`, `web/resources/portfolio-traffic-reports/index.html`, `web/resources/privacy-first-analytics/index.html`, `web/resources/saas-feedback/index.html`, `web/resources/self-hosted-feedback/index.html`, `web/resources/sentiment-only-feedback/index.html`, `web/resources/sentry-issue-triage/index.html`, `web/resources/server-side-error-capture/index.html`, `web/resources/subscriber-capture/index.html`, `web/resources/subscriber-confirmation-flow/index.html`, `web/resources/subscriber-csv-export/index.html`, `web/resources/team-member-site-access/index.html`, `web/resources/top-pages-reporting/index.html`, `web/resources/traffic-attribution-breakdown/index.html`, `web/resources/traffic-csv-export/index.html`, `web/resources/traffic-report-emails/index.html`, `web/resources/uptime-monitoring/index.html`, `web/resources/visitor-device-breakdown/index.html`, `web/resources/visitor-location-signals/index.html`, `web/resources/widget-appearance-controls/index.html`.
- [x] [I032] (P1) Improve Google indexing readiness for resource pages.
  ### Summary
  The public resource cluster needs stronger indexing signals after the pages were added: canonical sitemap URLs should match served trailing-slash URLs, the root page should be indexable, each resource page should have deeper visible FAQ/checklist content with matching structured data, and the main site plus repo docs should expose the resource hub.
  ### Deliverables
  - Align canonical, sitemap, Open Graph, JSON-LD, and internal links to the current public URL contract.
  - Make `/` an indexable public landing page while keeping `/login` available and canonicalized to root.
  - Add visible FAQ/checklist depth and Article, BreadcrumbList, and FAQPage schema to resource pages.
  - Link the resource hub from the public landing page and product documentation.
  - Update black-box SEO coverage for the expanded indexing contract.
  ### Resolution
  Standardized public SEO URLs on trailing-slash canonical forms for `/`, `/pricing/`, `/resources/`, and all resource detail pages, removed `/login` from `sitemap.xml`, and kept `/login` root-canonical for authentication flows. Replaced the root redirect/noindex page with the public landing page, added first-screen and CTA links to `/resources/`, and updated all affected public footer/resource links to root-relative canonical URLs. Added visible checklist and FAQ depth to every resource detail page, added hub guidance to `/resources/`, and extended resource JSON-LD with `datePublished`, `dateModified`, `author`, `publisher`, `BreadcrumbList`, and visible-content `FAQPage` schema. Updated README, PRD, and architecture docs to reference the canonical resource hub. Validation passed with JSON-LD parse checks, `git diff --check`, focused static SEO Playwright coverage, and final `make ci` with 454 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `PRD.md`, `README.md`, `tests/specs/seo-public-pages.spec.js`, public HTML pages under `web/`, all resource detail pages under `web/resources/`, `web/resources/index.html`, `web/resources/styles.css`, `web/robots.txt`, `web/sitemap.xml`.

- [x] [I033] (P1) Embed traffic pixel script in LoopAware core pages.
  ### Summary
  The LoopAware website does not load the traffic pixel (`pixel.js`), resulting in 0 tracked visits on its own dashboard.
  ### Deliverables
  - Add the traffic pixel script `<script defer src="https://loopaware.mprlab.com/pixel.js?site_id=a3222433-92ec-473a-9255-0797226c2273"></script>` to LoopAware's core HTML pages: `web/index.html`, `web/login/index.html`, `web/pricing/index.html`, `web/privacy/index.html`, `web/terms/index.html`, and `web/app/index.html`.
  - Fix pre-existing Go lint issues in the repository.
  ### Resolution
  Manually embedded the canonical traffic pixel script tag on all core HTML pages of the static frontend. Fixed pre-existing TypeScript index signature typing errors in the mobile scripts (`publish-android-play.mjs` and `submit-ios.mjs`). Verified all checks pass cleanly with `make lint` and the unit test suite.
  ### Changed Files
  `web/index.html`, `web/login/index.html`, `web/pricing/index.html`, `web/privacy/index.html`, `web/terms/index.html`, `web/app/index.html`, `mobile/scripts/publish-android-play.mjs`, `mobile/scripts/submit-ios.mjs`.

## Maintenance

- [x] [M408] (P1) Combine the reviewed Dependabot updates.
  Goal:
  Replace five Dependabot pull requests with one validated dependency update.

  Requirements:
  - Review PRs #346, #360, #361, #362, and #366.
  - Combine the Go, container, browser test, and mobile dependency updates.
  - Keep React Native and Metro aligned with Expo SDK 57.
  - Regenerate the prepared mobile projects through `make mobile-prepare-store`.
  - Complete applicable local checks and full GitHub CI before closing the replaced pull requests.

  Review:
  - PR #360 duplicates the gRPC update in PR #361.
  - The Go PR failures came from B103, which is resolved on the current base.
  - PR #346 requires the Go 1.27.1 image digest and its audit declaration to agree.
  - PR #362 updates Playwright and Node.js types. Its latest GitHub CI passed.
  - PR #366 requires current Expo declarations and regenerated native projects.
  - Expo 57.0.20 declares React Native 0.86.3. Use that version and matching Metro instead of the proposed 0.87.1.
  - Keep the reviewed safe-area-context 5.9.1 update. Its peer dependencies permit the selected React Native version.

  Validation:
  Baseline commit `38b28711b2d6687c2f078a36bfa1a586b4fe0bad` passed GitHub CI run `34333786058`.
  The combined changes reproduced the old container digest and Expo version audit failures.
  Local audit, build, lint, and mobile configuration checks passed.
  Go tests and race detection passed after native preparation completed.
  Native preparation completed with 165 recorded files.

  Full local `make ci` reached the container checks and failed at the Docker metadata write.
  The initial Go 1.27 lint run failed because the installed Staticcheck could not read its export data.
  Staticcheck 0.8.1 and the declared Go lint tools passed in local and GitHub CI.
  Local Docker writes fail with `meta.db: read-only file system`.

  Full GitHub CI run `34394734866` passed for implementation commit `4a5a777512b3f804601df1b8704999d91a06f56d`.
  This run completed the Docker and browser acceptance checks.

  Resolution:
  PR #369 contains the reviewed dependency updates and required validation corrections.
  PRs #346, #360, #361, #362, and #366 are closed and replaced by PR #369.

  Changed Files:
  `Dockerfile`, `Makefile`, `README.md`, `go.mod`, `go.sum`, and `.mprlab/ISSUES.md`.
  `scripts/audit-container-bases.sh`, both test package files, and both mobile package files.
  `mobile/scripts/validate-mobile-config.mjs` and the generated dependency, project, and digest files under `mobile/prepared/`.


### Recurring

- [ ] [M400R] (P2) Backlog hygiene and archive
  Goal:
  Keep the issue tracker reliable, readable, and focused on active work while preserving resolved history in the appropriate archive.

  Requirements:
  - Cadence: run weekly during active development and before each release cut.
  - Validate section names, identifier prefixes, recurrence suffixes, priority markers, dependencies, and duplicate IDs against the current `issues-md-format.md`.
  - Reconcile stale statuses, duplicate issues, broken references, obsolete instructions, and entries filed under the wrong section.
  - Before archival, update source documents with durable results from each resolved non-recurring issue.
  - Preserve the complete issue entry and its ID in the repository archive.
  - Keep active, blocked, planning, and recurring entries visible in `ISSUES.md`.

  Deliverables:
  - Normalized `ISSUES.md` structure and statuses.
  - Updated archive with complete entries removed from the active tracker.
  - A short `Last run:` note summarizing the cleanup and any follow-up issues filed.

  Validation:
  - Re-read `ISSUES.md` after edits and confirm every issue is under the right section with a unique section-aware ID.
  - Confirm recurring entries remain open and keep the `R` suffix.
  - Confirm no active, blocked, recurring, or planning work was archived.

- [ ] [M401R] (P2) Polish open issues
  Goal:
  Keep unresolved work executable by making each open issue concrete, ordered, and testable.

  Requirements:
  - Cadence: run weekly during active development and before handing a repo to automated execution.
  - Review every unresolved non-recurring issue for missing context, dependencies, repro steps, acceptance criteria, and validation expectations.
  - Make priorities concrete and ensure each open issue has actionable deliverables.
  - Merge duplicate open issues or add explicit dependency links when separate entries must remain.
  - Do not close or implement issues as part of this polish pass unless that work is separately requested.

  Deliverables:
  - Open issues with enough detail for a person or agent to execute without rediscovery.
  - New or updated dependency markers where ordering matters.
  - A short `Last run:` note listing the number of issues polished and any blockers found.

  Validation:
  - Sample the open entries after the pass and confirm each has clear next actions and validation expectations.
  - Confirm no recurring runbook was marked complete.
  - Confirm duplicates were merged or explicitly cross-referenced.

- [ ] [M402R] (P2) Architecture and policy review
  Goal:
  Catch architecture, policy, and workflow drift before it becomes hidden maintenance debt.

  Requirements:
  - Cadence: run monthly, before large refactors, and after major framework or runtime changes.
  - Review the codebase, docs, and workflow against `AGENTS.md`, `POLICY.md`, stack guides, and the current architecture notes.
  - Look for drift from forward-only contracts, edge-validation boundaries, smart-constructor usage, testing policy, and module ownership.
  - Classify each finding by its requested outcome. Record concrete scope, priority, and validation.
  - Close the pass with a no-action note only when the review finds no actionable drift.

  Deliverables:
  - Correctly classified issues for each actionable architecture or policy drift finding.
  - Updated notes on areas reviewed and areas intentionally left unchanged.
  - A short `Last run:` note with the review scope and outcome.

  Validation:
  - Confirm every finding is represented as an issue with owner-readable context and validation criteria.
  - Confirm no implementation changes were mixed into the review runbook unless separately requested.
  - Confirm all recurring runbooks remain open.

- [ ] [M403R] (P1) Dependency and security audit
  Goal:
  Keep third-party dependencies, runtime versions, and security-sensitive configuration within the current supported contract.

  Requirements:
  - Cadence: run weekly for active apps and before each release cut.
  - Inspect package managers, lockfiles, language toolchains, container bases, and generated clients for known vulnerabilities or stale direct dependencies.
  - Review auth, secret, CORS, CSP, SQL, network, and service-authorization configuration for drift from the current contract.
  - Prefer current supported dependencies; do not add compatibility shims for obsolete dependency behavior.
  - File each actionable vulnerability, unsupported runtime, or security-contract gap under its outcome-based issue section.

  Deliverables:
  - Documented audit commands or data sources used for the pass.
  - Updated issues for each actionable dependency or security finding.
  - A short `Last run:` note with clean result or follow-up issue IDs.

  Validation:
  - Rerun the repository-native audit, lint, or dependency checks used for the pass.
  - Confirm every finding is either filed, fixed under a separate issue, or explicitly marked not applicable with evidence.
  - Confirm no secrets or private payloads were written into the tracker.

  Last run: 2026-08-03. Baseline and final `make ci` runs passed; the final gate included vulnerability scans, policy audits, race coverage, and all 452 browser/API scenarios. Source review, live-safe exploit reproduction, exact-version extended CodeQL analysis, released-image inspection, and authenticated GitHub control queries produced BugFixes B069-B078. B069-B077 are resolved. B078's local fixes and evidence dispositions are complete, while 11 live alerts against the unchanged remote `master` commit remain open until the corrected source is pushed and default setup reruns. Dependabot and secret scanning report zero open alerts. No secret values were written into the tracker, and no release, publication, or production deployment was run.

- [ ] [M404R] (P1) CI, release, and artifact health
  Goal:
  Keep the repository's validation, release, publication, and generated artifact surfaces trustworthy.

  Requirements:
  - Cadence: run before every release, publish, or deploy, and weekly for critical services.
  - Verify repository-native CI, lint, format, coverage, release, publish, Docker image, Pages, and artifact workflows still match the documented contract.
  - Check generated artifacts, release tags, published images, and Pages outputs for source-to-public drift.
  - File concrete follow-up issues for failing gates, stale artifacts, missing release prerequisites, or undocumented workflow changes.
  - Do not perform production deployment from this runbook unless the operator explicitly requests that deployment.

  Deliverables:
  - Recorded gate status and artifact surfaces inspected.
  - Follow-up issues for each reproducible CI, release, publish, or artifact drift problem.
  - A short `Last run:` note with commands run and any skipped surfaces.

  Validation:
  - Use repository-native `make` targets or documented release helpers for checks.
  - Confirm release and deployment ownership boundaries remain separate.
  - Confirm public or published artifacts match the intended source revision when that surface is inspected.

- [ ] [M405R] (P1) Code contract and static hygiene
  Goal:
  Keep source contracts explicit, current, and statically guarded against policy drift.

  Requirements:
  - Cadence: run monthly and before large refactors.
  - Scan for dead code, unused exports, duplicated literals, silent fallbacks, legacy aliases, compatibility reads, and zero-but-invalid domain states.
  - Check static analysis, coverage, schema, and contract guards that are supposed to prevent drift.
  - File each concrete violation under its outcome-based issue section.
  - Keep the current canonical contract only; do not preserve obsolete behavior unless a product requirement explicitly says so.

  Deliverables:
  - Issue entries for each actionable static hygiene or contract violation.
  - Notes on static tools, searches, and contract guards used during the pass.
  - A short `Last run:` note with clean result or follow-up issue IDs.

  Validation:
  - Rerun the relevant static checks, contract tests, or repository searches used to identify drift.
  - Confirm every finding has a narrow follow-up issue and does not duplicate existing backlog work.
  - Confirm no implementation changes were mixed into the audit unless separately requested.

- [ ] [M406R] (P1) Production drift and health
  Goal:
  Detect when production, public, or scheduled runtime state has drifted from the intended repository contract.

  Requirements:
  - Cadence: run weekly for deployed services and after each publish or deploy.
  - Compare current source, runtime configuration, published images, public routes, scheduled jobs, and health checks for drift.
  - Inspect real operator-facing surfaces rather than assuming merged source is deployed.
  - File follow-up issues for stale images, stale Pages output, missing routes, failed monitors, invalid production config, or undocumented runtime differences.
  - Stop before production deploy or destructive operator actions unless the operator explicitly requests them.

  Deliverables:
  - Recorded source revision, public artifact, route, image, or health surfaces inspected.
  - Follow-up issues for each source-to-runtime drift finding.
  - A short `Last run:` note with evidence links or commands used.

  Validation:
  - Verify inspected production or public surfaces directly where access is available.
  - Confirm any deploy-required finding is filed with the exact publish/deploy boundary and owner.
  - Confirm no production state was changed by the audit unless explicitly requested.

- [ ] [M407R] (P2) Documentation and runbook hygiene
  Goal:
  Keep durable documentation and runbooks aligned with the current behavior users and operators actually rely on.

  Requirements:
  - Cadence: run before release cuts and after merge bursts that change user-facing or operator-facing behavior.
  - Review README, ARCHITECTURE, PRD, CHANGELOG, docs, runbooks, setup guides, and local workflow notes for stale behavior or missing new contracts.
  - Update docs when closed issues changed durable behavior, public APIs, operator workflows, release semantics, or deployment expectations.
  - Remove or rewrite stale instructions instead of preserving obsolete alternatives.
  - File separate issues for documentation gaps that require product or implementation decisions.

  Deliverables:
  - Updated documentation or filed follow-up issues for each gap.
  - A short `Last run:` note listing docs inspected and changes made.
  - Cross-references from archived issue history to durable docs when useful.

  Validation:
  - Check links, command names, paths, and public contract descriptions touched by the pass.
  - Confirm docs describe the current canonical path only.
  - Confirm issue archive and active tracker references remain consistent.

- [ ] [M001] (P0) Audit and harden SQL queries for security, correctness, and performance.
  ### Summary
  Review all database access paths in the Go backend and confirm SQL behavior is current, secure, and performant. This includes ORM-generated SQL (GORM) and any raw SQL paths used by repository/data-access layers.
  
  ### Analysis
  The backend stack (Go + PostgreSQL-oriented tooling) can accumulate query risk in three areas: security (unsafe interpolation), correctness drift (queries no longer matching current schema/usage), and latency (missing/ineffective indexes, N+1 patterns, over-fetching).
  
  This issue should produce a code-aware SQL audit that:
  - Enumerates all query entry points (repository methods, adapters, migrations, and any raw SQL strings).
  - Verifies parameterization and input handling at DB boundaries (no string-concatenated SQL from user input).
  - Validates query shape against current schema and access patterns.
  - Identifies expensive queries using execution plans and proposes targeted optimizations.
  
  ### Deliverables
  - Query inventory document in issue notes with:
    - Query location (file/function).
    - Query type (ORM-generated or raw SQL).
    - Risk classification (`secure`, `needs-fix`, `needs-optimization`).
  - Implemented fixes for all `needs-fix` security/correctness findings:
    - Parameterized statements/placeholders only.
    - Removal of unsafe dynamic SQL assembly.
    - Updated query logic to match current schema constraints.
  - Performance improvements for high-cost queries:
    - Add/adjust indexes where justified by access pattern.
    - Eliminate obvious N+1 and unnecessary column/row fetches.
    - Use pagination/bounds for unbounded list paths where applicable.
  - Integration test updates (black-box style) covering key data-access flows impacted by query changes.
  - Acceptance criteria:
    - No SQL injection-prone query construction remains.
    - All modified query paths pass existing integration tests.
    - At least one measured plan comparison (`EXPLAIN`/`EXPLAIN ANALYZE`) is captured for each optimized high-cost query, showing improved cost or runtime.
    - Changes are limited to required DB/query paths and documented in the issue with before/after rationale.
  ### 2026-05-01 Audit Notes
  - Security audit found no user-input SQL string concatenation in the Go backend; GORM calls and raw execution paths reviewed in this pass use placeholders or structured query APIs.
  - Dependency checks: `govulncheck ./...` reported 0 reachable vulnerabilities; `npm --prefix tests audit --audit-level=moderate` reported 0 vulnerabilities.
  - Fixed: favicon discovery now blocks localhost, private, special-use, link-local, multicast, and unspecified targets before dispatch; the default resolver transport bypasses environment proxies and rejects non-public DNS resolutions before dialing.
  - Optimized: favicon refresh remains isolated in `pkg/favicon` plus `SiteFaviconManager`; scheduled scans now queue from favicon metadata without selecting cached icon blobs for every site.
  - Added: opt-in live favicon integration coverage validates Google, Wikipedia, GitHub, Apple, Microsoft, and Reddit through the real HTTP resolver via `make test-live-favicons`.
  - Fixed: public feedback/subscription/confirmation rate limiting now stores one bounded counter per client IP, prunes expired windows, and rejects new clients once the active-window counter map is full.
  - Optimized: dashboard site listing now batches feedback, subscriber, visit, and unique-visitor counts for all listed sites instead of issuing four count queries per site.
  - Optimized: added composite indexes for the hot site/time/path/visitor/device/timezone visit aggregations, site-created feedback/subscriber lists, and LA Sentry issue/occurrence list paths.
  - Remaining before closing M001: decide pagination or rollup strategy for unbounded message/subscriber/Sentry issue lists and all-row attribution/device scans, then capture before/after `EXPLAIN` evidence for each additional query rewrite.

## Features

- [ ] [F035] (P1) {I023} Open each site on an Overview of its key metrics.
  Goal: Show the state of a site in its first screen.
  Requirements: Add an Overview as the default site view. Show visitors, new feedback, subscribers, uptime, and open LA Sentry issues, each with its change from the previous period of the selected traffic interval. Link each metric to its tab.
  Validation: Browser tests at desktop and 390-pixel widths confirm the metrics, their period changes, and the first-screen placement.

- [ ] [F034] (P2) {F030} Offer a sample workspace before the first install.
  Requirements: Let a new operator open read-only sample data in the dashboard views without creating a site. Label the sample data in every view, and keep it out of reports and exports.
  Validation: Browser tests confirm that sample data stays read-only and separate from account sites.

- [ ] [F033] (P2) {F029,F031,F035} Add a cross-site home overview of items that need attention.
  Requirements: Add a Home view with one card per site and a list of items that need attention: new feedback, open LA Sentry issues, failed health checks, unconfirmed subscribers, and collectors without recent events. Link each item to its site view. Apply the site access rules of `GET /api/sites`.
  Validation: Browser tests cover each item type and the access scope.

- [ ] [F032] (P2) {F031} Add a cross-site feedback inbox.
  Requirements: Add an Inbox view that lists feedback from all sites that the account can view. Filter by site, status, sentiment, and time, and show the new-message count in the header. Apply the site access rules of `GET /api/sites`.
  Validation: API and browser tests cover the access scope, filters, and live updates.

- [ ] [F031] (P1) Track feedback status and reply from the dashboard.
  Goal: Let a team see which feedback it has handled.
  Requirements: Store a New, Read, or Resolved state for each feedback message. Show the new-message count on the site and its Feedback tab. Add a Reply action that opens a prefilled email to an email contact. Filter by status, sentiment, and source page. Update other open dashboards through the feedback event stream.
  Validation: API tests cover state changes and authorization. Browser tests cover filters, live state updates, and the Reply link.

- [ ] [F030] (P1) {B190,I073,F029} Guide new sites through setup to a verified first event.
  Goal: Take a new operator from sign-in to the first recorded event.
  Requirements: Replace the empty dashboard of an account without sites with a four-step setup flow: name and address, collectors and traffic profile, install snippets, and live verification through the F029 install status. Let an operator leave and resume setup from the site.
  Validation: Browser tests cover the first sign-in, each step, resumed setup, and verification after a test event.

- [ ] [F029] (P1) Report install status and blocked origins for each collector.
  Goal: Confirm in the dashboard that each installed collector sends data from an allowed origin.
  Evidence: `PRD.md` names misconfigured allowed origins as the first risk. The dashboard shows no install status and no rejected requests.
  Requirements: For the feedback widget, subscribe form, traffic pixel or daily counter, and LA Sentry client, show Waiting for the first event or the time and origin of the last accepted event. Record recent requests rejected for a disallowed origin, and show each origin with an action that adds it to the allowed origins.
  Validation: API and browser tests cover the waiting state, an accepted event, and a rejected origin that the operator then allows.

- [x] [F028] (P1) {B170,B178} Resolve visitor countries and regions from local IP data.
  Report country and first-level region for eligible public IPs in detailed traffic, including stored visits.
  Use a local, versioned database and show IP estimates with their source. Store optional context-only browser timezone on incoming visits.
  Verify IPv4, IPv6, lookup misses, historical visits, report surfaces, and the packaged database.
  The backend image includes the December 2026 DB-IP snapshot. Report-time lookup enriches stored public IPs and uses a matching IP region to supplement country-only trusted edge data. Reports retain grouped visit and distinct visitor counts. Browser timezones marked as context appear in traffic exports.
  The historical and context-only HTTP regressions, scheduled email, configuration and container audits, ten browser parity cases, and 122 mobile app-flow cases passed. An isolated container started with the shipped snapshot. Independent review passed.
  Final `make ci` passed with the repository-pinned Gateway v9.1.0, including the Go race suite and all 501 browser and API cases.
  Changed files include the lookup and snapshot tools, visit collector and reports, API and dashboard clients, runtime config and Dockerfile, traffic documentation, and tests.

- [x] [F027] {B182,F026} Sort the site rows in portfolio traffic reports.
  Sort by visits, unique visitors, or site name in either direction. Default to visits with the highest count first.
  Use the existing web column headings and one compact mobile Sort menu.
  Apply the chosen order to site rows after a date-range change or return to the report.
  Verify both directions, ties, and the accessible sort state in browser and mobile app-flow tests.
  The browser and mobile tests reproduced the missing controls. All ten report browser cases and 120 iOS and Android app-flow cases passed, including keyboard sorting, menu checkmarks, focus restoration, and date-range changes. Browser and mobile type checks passed.
  Final `make ci` passed with all 499 browser and API integration cases.
  Changed files include `web/app/index.html`, `mobile/App.tsx`, `mobile/src/modal-menu.ts` (renamed from `mobile/src/account-menu.ts`), `mobile/scripts/test-app-flow.mjs`, `tests/specs/dashboard-report-trend.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [F026] {B181,I021,I065,F023,F024} Select a date range for portfolio traffic reports.
  Offer 30 days, 7 days, and 1 day on web Reports and mobile Statistics. Default to 30 days.
  Apply the selected range to the preview totals, trend, and site rows through the existing portfolio endpoint.
  Keep the preview range during navigation and apply it independently of the site dashboard interval and email schedules.
  Browser and mobile tests reproduced the missing selector. The focused tests cover the selected report, obsolete responses, and return navigation.
  The final focused checks passed nine report browser cases, 118 mobile app-flow cases, mobile API boundary checks, and browser and mobile type checks.
  Final `make ci` passed with 498 browser and API cases. The browser cases confirm narrow layout, custom report scope, and cancellation of an obsolete preview request.
  Changed files: `web/app/index.html`, `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/src/types.ts`, `mobile/scripts/test-app-flow.mjs`, `mobile/scripts/test-api-boundaries.mjs`, `tests/specs/dashboard-report-trend.spec.js`, `docs/dashboard.md`, and this tracker.

- [x] [F024] (P1) Open web reports from the account header
  Goal:
  Give web and mobile the same statistics icon position.
  Requirements:
  - Put the statistics icon immediately to the right of the avatar on both surfaces.
  - Open the existing web reports view from the icon.
  - Preserve the selected site, tab, traffic interval, and report controls.
  Validation:
  - Verify the web header through the browser and the mobile header through the app-flow harness.
  Result:
  The new tests failed before the application changes. The browser test and all 83 mobile app-flow checks now pass.
  Final `make ci` passed with the repository-pinned Gateway `v8.0.1` selected through the environment.
  Changed files: `web/app/index.html`, `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`,
  `tests/specs/dashboard-surface-parity.spec.js`, `tests/package.json`, `Makefile`, and `README.md`.

- [x] [F025] (P1) Add the web seven-day traffic selector
  Goal:
  Give web and mobile the same traffic interval choices.
  Requirements:
  - Add seven days to the web traffic selector.
  - Apply the interval to all traffic panels and CSV exports.
  - Preserve the interval after site changes and reports navigation.
  Validation:
  - Verify detailed and aggregate traffic through the browser.
  Result:
  The seven-day test failed before the application change. All three surface browser cases now pass.
  The tests cover six detailed requests, aggregate requests, CSV export, site changes, and reports navigation.
  Final `make ci` passed with the repository-pinned Gateway `v8.0.1` selected through the environment.
  Changed files: `web/app/index.html`, `tests/specs/dashboard-surface-parity.spec.js`, and `README.md`.


- [x] [F023] (P1) Open mobile statistics from the account header

  Goal:
  Give the operator one report screen for all sites that the account can view.

  Requirements:
  - Add a statistics icon immediately left of the account avatar.
  - Open a separate Statistics screen from the icon.
  - Include owned, created, and team sites. Include all sites for global administrators.
  - Open the selected site overview when the operator selects a report row.
  - Preserve the traffic interval. Preserve the previous site and tab on return without site selection.
  - Keep the selected-site schedule in its Reports tab. Move global traffic out of that tab.
  - Load current statistics automatically on entry and return from the background.
  - Preserve the owned scope for custom reports and email schedules.

  Validation:
  - Confirm expected failures through the mobile entry point and real HTTP endpoints.
  - Verify access, navigation, empty states, failures, and account isolation.
  - Verify narrow and large-text layouts in the iOS simulator.
  - Run final `make ci` and independent review.

  Implementation:
  The header opens Statistics independently of selected-site data.
  Site rows open their current authorized site overview and preserve the traffic interval.
  The report updates on entry, foreground return, and each 30-second synchronization interval.
  The client validates report scope, counts, and site identities before display.
  The API shares the site-access query with the site list. The owned scope retains its existing behavior.

  Validation results:
  - The initial mobile test failed because the statistics control was missing.
  - The initial HTTP test returned `owned` instead of `visible`.
  - Boundary and reconnection regressions failed before their corrections and passed afterward.
  - Focused HTTP tests passed for roles, membership removal, custom reports, and aggregate counts.
  - Mobile flows passed for navigation, errors, automatic recovery, and account isolation.
  - Native navigation passed in Expo Go on the 375-point iPhone SE simulator with iOS 27.
  - The largest accessibility text setting preserved report scrolling and site-row navigation.
  - Independent review found no remaining F023 code defects.
  - Full `make ci` passed with the installed Gateway `v8.0.1` executable selected through the environment.
  - The combined gate passed 83 mobile flows, 29 deployment policy cases, and 475 browser/API cases.
  - Source hashes matched the reviewed mobile files, backend files, HTTP test, and Makefile after CI.
  - The temporary simulator, fixture server, and Metro stopped. The existing simulator returned to its initial state.

  Resolution:
  Statistics opens from the header and covers all sites that the operator can view.
  Each report row opens its site overview. Per-site reports retain only their site schedule.

  Changed files:
  `Makefile`, `README.md`, `.mprlab/TERMINOLOGY.md`, `mobile/App.tsx`, `mobile/src/api.ts`, and `mobile/src/types.ts`.
  `mobile/scripts/test-app-flow.mjs`, `mobile/scripts/test-api-boundaries.mjs`, and this tracker.
  `internal/api/admin.go`, `internal/api/site_access.go`, `internal/api/portfolio_traffic_report.go`, and `internal/api/portfolio_visible_transport_test.go`.

- [x] [F022] (P1) Use unique visitors as the primary mobile traffic metric

  Goal:
  Make mobile traffic values, bars, and ranking use the same unique visitor metric.

  Requirements:
  - Use unique visitors for Trend, top pages, sources, devices, and locations.
  - Show page views as explicitly labeled supporting information.
  - Keep Returning as a separate visitor engagement metric.
  - Count each nonempty visitor ID once per final normalized bucket.
  - Apply the selected ranking before result limits.
  - Keep site, interval, bot, and aggregate-profile restrictions.
  - Keep current web and email reports on their page-view ranking.
  - Validate detailed bucket counts at the mobile API boundary.

  Decision:
  Add `unique_visitor_count` beside `visit_count` in detailed breakdowns.
  Mobile selects `sort=unique_visitors`. The API default is `page_views`.
  Count device categories after viewport classification and locations after inference.
  Unique counts across buckets and dates are not additive.

  Validation:
  - Reproduce the displayed metric mismatch through the mobile entry point.
  - Verify distinct visitor counts and selected order through real HTTP endpoints.
  - Verify repeated visitors, normalization, limits, unknown IDs, bots, sites, and intervals.
  - Verify invalid sorting, deterministic ties, and aggregate unavailability.
  - Verify values, bar widths, labels, and data updates in the mobile app.
  - Verify native software layouts and run final `make ci`.

  Implementation:
  - Add required unique visitor counts beside page views in detailed API buckets.
  - Select the API order through a validated `page_views` or `unique_visitors` value.
  - Deduplicate visitors after final path, source, device, and location normalization.
  - Keep page-view ranking as the default for current web and email reports.
  - Use unique counts for mobile overview values and detailed traffic bars.
  - Show page views separately and preserve the Returning formula.
  - Give each chart row an accessible metric value and zero-width bars for zero visitors.
  - Update the API and mobile documentation and regenerate prepared inputs.

  Validation results:
  - The new HTTP test first returns the wrong top page under unique sorting.
  - The new mobile test first shows 12 visits as primary instead of 8 unique visitors.
  - Both failures are preserved as diagnostic evidence.
  - All internal API tests pass, including two new HTTP scenarios.
  - All 65 mobile app-flow scenarios, API boundary checks, and TypeScript checks pass.
  - Both native platforms show unique metrics, page-view details, and readable large-text chart rows.
  - iOS preserves aggregate request counts and unavailable visitor metrics.
  - Android sends the unique sort after a 7d selection.
  - A supplemental visible-date assertion is interrupted during software test device cleanup.
  - Completed app-flow and HTTP tests verify interval values and updates.
  - Native preparation passes. Independent review finds no product blocker.

  - Initial CI finds an unused helper after the device refactor.
  - Remove the unused helper. `make lint` and final `make ci` pass.
  - Final CI passes 65 mobile scenarios, 29 deployment checks, and 475 browser/API cases.
  - Changed prose review and `git diff --check` pass.

  Resolution:
  Mobile traffic values, bar lengths, and ranking use unique visitors consistently.
  Page views remain explicit supporting information. Returning stays a separate engagement metric.

  Changed files:
  - Repository commands and docs: `Makefile`, `.mprlab/ISSUES.md`, `.mprlab/TERMINOLOGY.md`, and `README.md`.
  - API source: `internal/api/admin.go`, `internal/api/site_stats.go`, `internal/api/traffic_sort.go`, and `internal/api/traffic_report_schedule.go`.
  - API tests: `internal/api/traffic_unique_transport_test.go`, `internal/api/admin_helpers_test.go`, `internal/api/admin_test.go`, `internal/api/site_stats_additional_test.go`, `internal/api/traffic_interval_transport_test.go`, and `internal/api/traffic_report_schedule_test.go`.
  - Mobile source: `mobile/App.tsx`, `mobile/src/api.ts`, and `mobile/src/types.ts`.
  - Mobile tests: `mobile/scripts/test-app-flow.mjs` and `mobile/scripts/test-api-boundaries.mjs`.
  - Generated inputs: matching copies in `mobile/prepared/` and `mobile/prepared/ios/LoopAware.xcodeproj/project.pbxproj`.

- [x] [F021] (P1) Open detail tabs from mobile overview cards

  Goal:
  Open the corresponding detail tab when the operator selects an overview card.

  Requirements:
  - Connect Feedback, Subscribers, Visits, Health, and Sentry cards to their existing tabs.
  - Make the full card an accessible button with a distinct name.
  - Keep zero-count cards available.
  - Preserve the selected site and traffic interval.
  - Reveal the selected tab and give accessibility focus to the destination heading.

  Validation:
  - Add public app-flow regressions before production edits.
  - Activate each card separately from the existing tabs.
  - Verify all destinations and native navigation presentation.
  - Run focused mobile checks and final stack `make ci`.

  Implementation:
  Each complete overview card opens its corresponding existing tab.
  The selected site and traffic interval remain selected. Zero counts do not disable navigation.
  The selected tab becomes visible. Accessibility focus moves to the destination heading.
  Other statistic grids remain informational.

  Validation results:
  The initial public regression failed because `View feedback` did not exist as a card action.
  The tests use distinct action names to select the overview cards.
  All five destinations passed public app-flow checks and native navigation on iOS 27 and Android 17.
  Accessible names, values, and selected-tab state were present in the native hierarchy.

  App-flow checks verified the destination focus command. Screen-reader announcements were not exercised.
  Final `make ci` passed. P004 records the selected runtime and complete validation result.

  Changed files:
  `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, `README.md`, and this tracker.

  Resolution: The five overview cards open their corresponding detail tabs.

- [x] [F020] (P1) Add a search icon to the mobile site selector
  Goal:
  Help the operator find a site through a filter above the site cards.

  Evidence:
  The owner supplied an annotated mobile screenshot on October 27, 2026.
  The marked area is the `SITES` row above the horizontal site cards.
  Before implementation, `SitesRail` displayed all visible sites without a filter.

  Requirements:
  - Add a magnifying-glass icon on the right of the `SITES` label in the same row.
  - Show only the icon, without a visible `Find` label or text field in that row.
  - Match the icon size to the `SITES` text and align both controls vertically.
  - Open the site filter when the operator selects the icon.
  - Give the icon an accessible `Find sites` label.
  - Filter the site cards automatically as the operator enters text.
  - When the field is empty, show all sites available to the signed-in account.
  - Show a clear empty state when no sites match.
  - Preserve the selected site and its dashboard when the filter hides its card.

  Details:
  Show the search input when the operator selects the icon.
  Match part of the site name or configured origins without regard to letter case.
  Include secondary domains in the current origin string.
  Keep the query in the mounted dashboard view.
  Clear the query when the filter closes or the dashboard view ends.

  Validation:
  - Verify the row displays `SITES` and the search icon without a visible `Find` label.
  - Select the icon and verify the site filter opens.
  - Enter text through the mobile app entry point and verify that only matching site cards remain.
  - Verify matches by site name and domain, including different letter cases.
  - Clear the field and verify all available site cards return.
  - Verify a query with no matches shows the empty state.
  - Select a filtered site and verify its dashboard opens.
  - Verify placement, text size, keyboard behavior, and accessible labels in an iOS simulator or Android emulator.

  Status:
  The `SITES` row now shows the search icon with an accessible `Find sites` name.
  The icon shares the label size and opens the field below the row.
  Matches update automatically from the current authorized sites, including secondary domains.
  Filtering preserves the selected site and dashboard. Clear restores all cards and keeps the field active.
  Close clears the query and dismisses the keyboard.

  All 40 public app-flow cases passed, including both platform adapters and site-list updates.
  iPhone 18 Pro simulator checks passed on iOS 27 with Expo Go 57.
  Native checks verified keyboard behavior, first-tap selection, accessible labels, and Light/Dark contrast.
  The native hierarchy did not verify accessibility focus after the filter closed.
  Android emulator visuals were not exercised.

  Prepared sources matched the application. Complete local `make ci` passed, including all 475 integration cases.
  Resolution: The search icon and automatic site filter are implemented and verified.

  Changed files:
  `mobile/App.tsx`, `mobile/scripts/test-app-flow.mjs`, and generated files under `mobile/prepared/`.
  Documentation: `README.md`, `.mprlab/TERMINOLOGY.md`, and this tracker.

- [x] [F018] (P1) Add mobile account settings through an avatar menu
  Goal:
  Give the operator one place for account details, roles, theme selection, and sign-out.

  Evidence:
  The owner supplied an annotated mobile screenshot on October 27, 2026.
  The mobile header currently displays the account email and a `Sign out` button.
  The account response contains `role` and optional `avatar.url` values.
  Each visible site contains its `access_role` value.

  Requirements:
  - Add an avatar menu to the mobile header.
  - Add a `Settings` menu item that opens a separate settings screen.
  - Show the signed-in email and roles on that screen.
  - Move the `Sign out` button from the dashboard header to that screen.
  - Add a theme selector with `Light`, `Dark`, and `System` choices to that screen.
  - Apply an explicit `Light` or `Dark` choice throughout the app immediately.
  - When `System` is selected, follow the system appearance and apply subsequent system changes automatically.
  - Store each theme choice automatically and restore the choice when the app opens again.
  - Provide a return path to the dashboard.

  Details:
  Show the account role and the access role for each visible site, with clear labels.

  Decision:
  Use the account image when present. Otherwise show a circular initial from the account email.

  Validation:
  - Open the avatar menu and select `Settings` through the mobile app entry point.
  - Verify the email and roles for accounts with different site access.
  - Return to the dashboard and verify the selected site and tab remain selected.
  - Verify successful sign-out and a visible error when sign-out fails.
  - Verify the header has the avatar menu and settings contains the `Sign out` button.
  - Select each theme choice and verify its appearance across settings and the dashboard.
  - Change the system appearance and verify `System` follows the change.
  - Change the system appearance and verify explicit `Light` and `Dark` choices remain selected and applied.
  - Open the app again and verify the stored theme choice is restored.
  - Verify navigation and accessible control labels in an iOS simulator or Android emulator.

  Status:
  The avatar menu opens settings with email, account role, and each visible site role.
  Sign-out is available on settings and preserves the theme preference.
  The shared provider applies Light, Dark, or System throughout the app and native interface.
  All 31 public app-flow cases passed, including storage errors, ordered writes, navigation, and accessibility focus.
  iPhone 18 Pro simulator checks passed on iOS 27 with Expo Go 57.
  Live System changes, foreground return, explicit themes, sign-out, and cold preference restoration were verified.
  Android focus is covered through the public harness. Generated Android appearance configuration is automatic.
  Android emulator visuals were not exercised.
  Prepared-source validation and complete local `make ci` passed after the final test typing correction.
  The complete run passed all 475 browser cases, 31 mobile app cases, and 29 SDK policy cases.
  Resolution: Account settings and automatic theme persistence are implemented and verified.

  Changed files:
  `mobile/App.tsx`, `mobile/src/theme.ts`, `mobile/src/account-menu.ts`, `mobile/app.config.js`, and `mobile/scripts/test-app-flow.mjs`.
  Also changed: `Makefile`, `README.md`, this tracker, and generated files under `mobile/prepared/`.

- [x] [F019] (P1) Add a seven-day mobile traffic selector
  Goal:
  Let the operator select seven days of traffic from the mobile dashboard.

  Evidence:
  The owner supplied an annotated mobile screenshot on October 27, 2026.
  Before implementation, the selector offered `All`, `30d`, and `1d`.
  The mobile type and shared API interval parser did not include `7days`.
  Trend and Engagement already accepted `days=7` in their public API handlers.
  Detailed Trend already defaulted to seven days, with an existing public API test for that response.
  Stats, Attribution, Devices, and Locations used the shared interval parser, which rejected `7days`.

  Requirements:
  - Add a `7d` choice beside the existing traffic choices.
  - Apply the selected window to all traffic metrics and lists in the selected-site view.
  - Load the selected window automatically after selection or a site change.
  - Preserve the aggregate analytics restrictions for aggregate sites.
  - Reuse the existing queries that accept a day count.
  - Extend the shared interval contract so all affected panels can use the same seven-day choice.

  Details:
  Place the choices in this order: `All`, `30d`, `7d`, `1d`.
  Use the current UTC day and the preceding six UTC days, consistent with the existing 30-day window.
  Define one `7days` interval across the mobile client and the required backend endpoints.

  Validation:
  - Select `7d` through the mobile app entry point and verify the selected state.
  - Verify every affected request uses the same seven-day window.
  - Verify inclusion and exclusion at the UTC window boundary through public API tests.
  - Switch between all four choices and verify their displayed results.
  - Verify all choices remain usable in an iOS simulator or Android emulator.

  Status:
  Added `All`, `30d`, `7d`, and `1d` with accessible selected states.
  The shared `7days` interval applies to all traffic panels and both CSV export profiles.
  Public HTTP tests verified the exact UTC boundary, site isolation, bot exclusion, and aggregate restrictions.
  All 33 mobile app-flow cases passed, including every interval and site changes.
  iPhone 18 Pro simulator checks passed on iOS 27 with Expo Go 57.
  All four choices fit the screen and exposed their selected state.
  Aggregate site changes retained `7d` and unavailable metrics. Android emulator visuals were not exercised.
  Prepared sources matched the application. Complete local `make ci` passed, including all 475 integration cases.
  Resolution: The seven-day mobile selector and shared API interval are implemented and verified.

  Changed files:
  `internal/api/admin.go`, `internal/api/admin_helpers_test.go`, and `internal/api/traffic_interval_transport_test.go`.
  Also changed: `mobile/App.tsx`, `mobile/src/types.ts`, `mobile/scripts/test-app-flow.mjs`, and generated files under `mobile/prepared/`.
  Documentation and commands: `README.md`, `Makefile`, and this tracker.

- [ ] [F017] (P1) {P003} Add read-only MCP access through the shared utils package.
  Goal:
  Expose authorized LoopAware reads through released `utils/mcpauth` and the official MCP SDK.
  Requirements:
  - Implement the contract in `.mprlab/MCP-ADOPTION.md`.
  - Associate verified TAuth subjects with existing accounts through transactional identity links.
  - Share query services and resource authorization between REST and MCP.
  - Add the six bounded read-only tools and preserve aggregate analytics restrictions.
  - Declare the OAuth resource and public MCP routes without removing REST network restrictions.
  - Keep LLM Proxy, ISSUES.md, and TAuth migrations outside this change.
  Deliverables:
  - MCP endpoint, resource metadata, typed tools, configuration, and public integration tests.
  - Updated package dependencies, Make targets, architecture, and operator documentation.
  Validation:
  - Preserve the initial CI result and expected failing public MCP test.
  - Verify real TAuth subject correspondence, scope checks, site isolation, and identity transactions.
  - Verify strict protocol policy, limits, cancellation, safe errors, and absence of tool side effects.
  - Require 100 percent statement coverage for new packages and passing race tests.
  - Run final `make ci` and independent architecture review.
  Status:
  P003 records the detailed plan. Source implementation has not started.

- [x] [F016] (P1) {P001} Add restricted aggregate analytics for selected sites.
  Goal:
  Supply automatic daily usage counts without persistent visitor records.

  Requirements:
  - Implement the complete contract in `.mprlab/CHILD-AUDIENCE-ANALYTICS.md`.
  - Select an immutable traffic profile at site creation and enforce it at collection boundaries.
  - Use a separate aggregate site for the native game. Keep existing sites in their current profile.
  - Keep identifying request fields outside persistent analytics data and collector logs.
  - Supply accurate dashboard, export, and scheduled report behavior for aggregate sites.
  - Connect bounded retention and verify site-data removal through the production entry points.
  - Keep parent feedback and its data declaration separate from automatic analytics.
  - Update service documentation from the verified implementation.

  Validation:
  - Confirm the expected failure through real HTTP and client integration cases before implementation.
  - Verify concurrent counts, rejected requests, unavailable metrics, log redaction, retention, and removal.
  - Pass the focused repository targets and final `make ci`.
  - Record deployed behavior and store acceptance separately from repository completion.

  Resolution:
  - The aggregate collector stores only the site ID, UTC date, and atomic request total.
  - Profiles are fixed at creation. Detailed collection rejects aggregate sites.
  - Dashboards, exports, and reports mark unavailable visitor metrics explicitly.
  - Collector logs exclude request identities. Startup and daily cleanup enforce the configured retention window.
  - HTTP tests verify concurrent requests, rejected inputs, database failures, panic logs, retention, reports, and site removal.
  - Native client boundary tests and all 465 browser integration tests passed.
  - Final `make ci` passed on September 8, 2026, including dependency audits and race tests.
  - Gateway B539 passed its real Caddy proxy log test. Its final CI and production activation remain separate gates.
  - Production site creation, deployment, and Allergy Wheel store acceptance remain pending.

- [x] [F015] (P1) Publish the LoopAware refund policy.
  Goal:
  LoopAware offers an unconditional full refund for each LoopAware charge when
  the customer requests the refund within 14 calendar days.

  Requirements:
  - Apply the policy to sales-assisted purchases, initial payments, and renewals.
  - Define eligibility by a LoopAware charge and not by the checkout channel.
  - Do not require a reason for the refund request.
  - Link the pricing refund answer to the Terms of Service.

  Deliverables:
  - Updated `web/terms/index.html` and `web/pricing/index.html`.
  - Added browser coverage for the public refund terms.

  Validation:
  - `make test-integration` passed with 457 integration scenarios.
  - `make test-integration-browser-security` passed with 100 browser-security scenarios.
  - `make ci` passed with 457 integration scenarios.

- [x] [F001] (P0) Add a developer LA Sentry client type and protected monitoring surface.
  ### Summary
  Extend LoopAware with a Sentry-inspired developer monitoring surface owned by LoopAware. Treat `LA Sentry` as a first-class client type for developers, distinct from the existing feedback widget, subscribe form, and traffic pixel clients. This is not a generic public event endpoint and should not add Sentry as a commercial dependency.
  ### Product Decisions
  - Name the dashboard section `LA Sentry`.
  - Reserve the `/sentry/*` route namespace for developer monitoring.
  - Use `/sentry/errors` as the protected error ingestion endpoint.
  - Do not add `/public/errors`.
  ### Access Model
  `/sentry/errors` must not be public. The MVP should accept server-to-server submissions authenticated with a per-site/project ingest token or signed request header. The authenticated dashboard remains protected by the existing TAuth session model.
  Browser-side capture is out of MVP unless a non-secret protection model is explicitly designed, because browser scripts cannot keep ingest credentials private.
  ### Data Model
  Add first-class developer monitoring records rather than overloading feedback. Store grouped issues separately from raw occurrences.
  A developer issue should track:
  - Grouping key.
  - Title.
  - Status (`unresolved`, `resolved`, `ignored`).
  - Level.
  - Platform.
  - Environment.
  - Release.
  - First seen.
  - Last seen.
  - Occurrence count.
  A developer error occurrence should store:
  - Raw message.
  - Exception type.
  - Stack frames.
  - Request metadata.
  - User hash.
  - Tags.
  - Extra JSON.
  - Received timestamp.
  ### Ingest Contract
  Accept JSON shaped around error events: `site_id`, `event_id`, `timestamp`, `platform`, `environment`, `release`, `level`, `message`, `exception_type`, `stacktrace`, `request`, `user_hash`, `tags`, and `extra`.
  Validate required fields at the edge, normalize stack frames through smart constructors, compute a stable grouping key from exception type/message/top in-app frame, and reject unknown sites or invalid credentials before persistence.
  ### Dashboard Plan
  Add a `LA Sentry` tab to the existing static dashboard beside Feedback, Subscriptions, and Traffic. The first view should show issue title, level, environment, release, count, last seen, and status.
  The issue detail view should show the latest occurrence stack, request context, tags, and recent occurrences, with actions to resolve, reopen, or ignore an issue.
  ### Alert Plan
  Reuse the existing Pinguin notification path for first-seen and regressed issues. Do not email every occurrence. Add configurable alert policy later for threshold bursts such as `N occurrences in M minutes`.
  ### Developer Client Type
  Add a new `LA Sentry` client type for developer error monitoring. The client should be configured per site/project with a protected ingest endpoint, credentials, environment, release, and optional tags. It should submit developer error events to LoopAware without sharing secrets through browser-delivered code.
  Start with a small Go client/middleware that PoodleScanner can use: recover panics around HTTP handlers, submit explicit `CaptureError(ctx, err, attrs)` events, include request metadata, and support environment/release configuration.
  Add frontend/browser capture only after the protected-ingest model is clarified.
  ### Deliverables
  - First-class `LA Sentry` developer client type.
  - Server-side Go client/middleware for protected error capture.
  - Protected `/sentry/errors` backend contract.
  - Migrations/models for developer issues and occurrences.
  - Dashboard `LA Sentry` tab.
  - Issue grouping.
  - First-seen/regression notifications.
  - Black-box API/dashboard coverage.
  - Follow-up PoodleScanner Go client integration issue if needed.
  ### Docs/Refs
  - `cmd/server/routes.go`
  - `internal/api`
  - `internal/model`
  - `internal/storage/migrations.go`
  - `internal/notifications`
  - `web/app/index.html`
  ### Resolution
  Implemented protected LA Sentry ingest with per-site token rotation, grouped developer issues and occurrences, authenticated dashboard APIs, the dashboard LA Sentry tab, a Go client/middleware package, docs, and black-box API/dashboard coverage. `make ci` passed.
  Post-review hardening now retries concurrent first-occurrence races, atomically increments grouped issue counts, bounds browser rate-limit state, rejects spoofed browser payload URLs, and strips query/fragment secrets from Go middleware request metadata. `make ci` passed.
- [ ] [F002] (P1) {F001} Add a Node.js LA Sentry server client.
  ### Summary
  Provide a first-party Node.js package for protected server-side LA Sentry ingest. This client should target backend runtimes only and must not expose ingest tokens through browser-delivered code.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `captureError(error, attrs)` helper that submits the documented `/sentry/errors` payload.
  - Express-compatible middleware for request metadata and thrown error capture.
  - Package README with token handling guidance and a minimal integration example.
  - Black-box integration coverage against the LoopAware ingest API.
- [x] [F003] (P1) {F001} Add a Python LA Sentry server client.
  ### Summary
  Provide a first-party Python package for protected server-side LA Sentry ingest. This client should support common WSGI/ASGI service usage without requiring the commercial Sentry SDK.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `capture_error(error, attrs)` helper that submits the documented `/sentry/errors` payload.
  - WSGI and ASGI middleware for request metadata and uncaught exception capture.
  - Package README with token handling guidance and Flask/FastAPI examples.
  - Black-box integration coverage against the LoopAware ingest API.
  ### Resolution
  Added `clients/python/la_sentry` with validated config/capture dataclasses, explicit `capture_error`, WSGI/ASGI middleware, docs, and integration coverage that runs a real Python process against `/sentry/errors`. `make ci` passed.
- [ ] [F004] (P2) {F001} Add a Ruby LA Sentry server client.
  ### Summary
  Provide a first-party Ruby package for protected server-side LA Sentry ingest.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `capture_error(error, attrs)` helper that submits the documented `/sentry/errors` payload.
  - Rack middleware for request metadata and uncaught exception capture.
  - Package README with token handling guidance and Rails/Rack examples.
  - Black-box integration coverage against the LoopAware ingest API.
- [ ] [F005] (P2) {F001} Add a PHP LA Sentry server client.
  ### Summary
  Provide a first-party PHP package for protected server-side LA Sentry ingest.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `captureError(Throwable $error, array $attrs = [])` helper that submits the documented `/sentry/errors` payload.
  - PSR-15 middleware for request metadata and uncaught exception capture.
  - Package README with token handling guidance and framework-neutral examples.
  - Black-box integration coverage against the LoopAware ingest API.
- [ ] [F006] (P2) {F001} Add a Java/Kotlin LA Sentry server client.
  ### Summary
  Provide a first-party JVM package for protected server-side LA Sentry ingest.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `captureError(Throwable error, attrs)` helper that submits the documented `/sentry/errors` payload.
  - Servlet filter support for request metadata and uncaught exception capture.
  - Package README with token handling guidance and Java/Kotlin examples.
  - Black-box integration coverage against the LoopAware ingest API.
- [ ] [F007] (P2) {F001} Add a .NET LA Sentry server client.
  ### Summary
  Provide a first-party .NET package for protected server-side LA Sentry ingest.
  ### Deliverables
  - Client configuration for endpoint, site ID, ingest token, environment, release, and default tags.
  - `CaptureError(Exception error, attrs)` helper that submits the documented `/sentry/errors` payload.
  - ASP.NET Core middleware for request metadata and uncaught exception capture.
  - Package README with token handling guidance and minimal API/controller examples.
  - Black-box integration coverage against the LoopAware ingest API.
- [x] [F008] (P1) {F001} Add browser JavaScript LA Sentry capture with origin-bound ingest.
  ### Summary
  Implement the P001 browser design as a standalone browser harness that captures frontend errors without exposing the protected server-side ingest token.
  ### Product Decisions
  - Use `/sentry/browser-errors` for browser events so `/sentry/errors` remains token-protected server-to-server ingest.
  - Authenticate browser events with the configured site ID plus the site's `allowed_origin` rules, not a browser-visible secret.
  - Keep browser event request metadata minimized to sanitized URL, referrer, and user agent.
  - Keep source map upload and source-map resolution out of scope for this issue.
  ### Deliverables
  - `web/la-sentry.js` browser harness with automatic unhandled error/rejection capture and explicit `LASentry.captureError`.
  - Origin-bound browser ingest endpoint with public CORS preflight and rate limiting.
  - Browser integration page and black-box Playwright coverage.
  - README docs for browser setup and the non-secret protection model.
  ### Resolution
  Added `/sentry/browser-errors` with allowed-origin validation, rate limiting, JavaScript platform normalization, and minimized request metadata. Added `web/la-sentry.js`, a dashboard browser snippet, a browser integration page, docs, and black-box API/browser coverage. `make ci` passed.
- [x] [F009] (P1) Add Expo-compatible mobile feedback widget support.
  ### Summary
  Mobile apps need a native feedback button equivalent to the web feedback widget, with screen and app context attached to each submission. This is separate from LA Sentry error capture and should not require native code for the first version.
  ### Deliverables
  - Add a public mobile feedback submission contract that validates a registered mobile app for the selected site.
  - Persist and return mobile source, screen, app metadata, and bounded context with feedback messages.
  - Display mobile feedback context in the dashboard Feedback tab without changing web widget behavior.
  - Add an Expo-compatible React Native feedback client with explicit screen/context props.
  - Document setup and add black-box API/dashboard coverage.
  ### Resolution
  Added registered mobile app records per site, authenticated mobile-app list/create endpoints, and `/public/mobile-feedback` for native app feedback submissions with registered client validation. Feedback records now preserve source kind, mobile client ID, screen, app metadata, and bounded JSON context, and the dashboard renders/searches mobile metadata inside the Feedback table without changing web widget submissions. Added an Expo-compatible React Native feedback button/provider client plus README/client docs. Validation passed with baseline `make ci`, focused `go test ./internal/api ./internal/model ./internal/storage`, `npm --prefix tests run typecheck`, `git diff --check`, and Docker-backed `LOOPAWARE_TEST_SUITE=test:all ./tests/scripts/run-integration.sh` with 409 specs.
  Post-review hardening rejects browser-origin mobile feedback submissions before public app-client validation and wires the React Native client package into the Makefile-backed TypeScript check.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `Makefile`, `README.md`, `clients/README.md`, `clients/react-native/package.json`, `clients/react-native/README.md`, `clients/react-native/src/index.tsx`, `clients/react-native/tsconfig.json`, `clients/react-native/types/react.d.ts`, `clients/react-native/types/react-native.d.ts`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/admin.go`, `internal/api/public.go`, `internal/model/models.go`, `internal/model/mobile_feedback.go`, `internal/storage/database.go`, `internal/storage/migrations.go`, `tests/helpers/api.js`, `tests/specs/api-public.spec.js`, `tests/specs/dashboard-feedback.spec.js`, `web/app/index.html`.
- [x] [F010] (P1) Add per-site team members.
  ### Summary
  Site admins need to add individual Google-authenticated email addresses to one site so those teammates can see that site's existing dashboard data after login.
  ### Product Decisions
  - Keep team membership attached directly to a site; do not introduce reusable teams or multi-site team management.
  - Treat existing site owners, creators, and global admins as site admins for this narrow feature.
  - Store normalized email addresses; Google authentication remains the only login path.
  - Team members receive read-only site access and do not manage site settings, team membership, tokens, or schedules.
  ### Deliverables
  - Per-site team member model and migration.
  - Authenticated API routes for site admins to list, add, and remove team members.
  - Membership-aware site listing and read-only site data access.
  - Dashboard controls for adding/removing team emails and read-only behavior when a team member views an assigned site.
  - Black-box API/dashboard coverage.
  ### Resolution
  Added direct per-site team member assignments keyed by normalized email, migrated the new table, and made site listing plus read-only site data endpoints include matching team-member access. Site admins can list, add, and remove team emails through `/api/sites/:id/team`, while team members cannot mutate site settings, membership, subscribers, Sentry state, tokens, or traffic report schedules. The dashboard includes an Admin section for site managers and hides those team management controls when the selected site has `access_role: "team_member"`. README documents the new role contract and API endpoints. Validation passed with `go test ./internal/model ./internal/storage ./internal/api ./cmd/server`, `npm --prefix tests run typecheck`, `make test-integration-api`, and final `make ci` with 418 Playwright/API integration specs.
  Post-review fix restored the missing-subscriber delete response to `unknown_subscription` and added API coverage for that contract. Final validation passed with `make test-integration-api` and `make ci` with 419 Playwright/API integration specs.
  UI refinement moved team-member management into an Admin dashboard section that is visible only for sites the current user can manage; assigned read-only team members do not see the Admin section for those sites. Validation passed with `make test-integration` and final `make ci`, both with 418 Playwright/API integration specs.
  Traffic report scheduling now supports manager-only, whole-team, and selected-team-member recipients for selected-site reports. Selected recipients are validated against current per-site team membership, whole-team sends resolve the owner/creator plus current team members at delivery time, and the dashboard Traffic card exposes the recipient selector for site managers. Validation passed with `go test ./internal/model ./internal/api`, `make lint-js`, `make test-integration-api`, `make test-integration`, and final `make ci` with 423 Playwright/API integration specs.
  Review follow-up made scheduled multi-recipient report delivery non-retryable after partial success so already-delivered recipients are not emailed again, while test-report sends still surface partial failures. Favicon and feedback SSE streams now use the same team-member view-access filter as the read APIs. Validation passed with focused `go test ./internal/api -run 'TestTrafficReportSchedulerDoesNotRetryPartialTeamDelivery|TestTrafficReportSchedulerRecordsSendFailure|TestStreamFaviconUpdatesAllowsTeamMemberSite|TestStreamFeedbackUpdatesAllowsTeamMemberSite|TestStreamFaviconUpdatesSkipsUnauthorizedSite|TestStreamFeedbackUpdatesSkipsUnauthorizedSite'` and final `make ci` with 423 Playwright/API integration specs.
  Review follow-up rejects RFC 5322 display-name forms for site team-member emails so invites store only the Google login addr-spec that access checks compare. Focused validation passed with `make test-unit` and `make test-integration-api`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `README.md`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/admin.go`, `internal/api/admin_helpers_test.go`, `internal/api/portfolio_traffic_report.go`, `internal/api/sentry.go`, `internal/api/site_access.go`, `internal/api/traffic_report_schedule.go`, `internal/api/traffic_report_schedule_test.go`, `internal/model/site_team.go`, `internal/model/traffic_report_schedule.go`, `internal/model/traffic_report_schedule_test.go`, `internal/storage/database.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `tests/specs/dashboard-site-actions.spec.js`, `tests/specs/dashboard-traffic.spec.js`, `web/app/index.html`.
- [x] [F011] (P1) Add a native operator mobile app.
  ### Summary
  Operators need a downloadable iOS and Android client that logs in with the same Google/TAuth identity and shows the same sites, stats, feedback, subscribers, LA Sentry issues, traffic reports, and role-aware data available in the web dashboard.
  ### Deliverables
  - Replace the default Expo scaffold in `mobile/` with a LoopAware operator app.
  - Use TAuth native Google sign-in with system-browser PKCE and standard TAuth cookies; do not add mobile bearer-token auth to the backend.
  - Load authenticated data from the existing `/api` endpoints with the same site-access semantics as the web dashboard.
  - Add iOS and Android bundle/package configuration, custom scheme, and EAS build profiles.
  - Add Makefile targets for mobile validation, local iOS/Android runs, and EAS builds.
  - Add CI/config validation that fails when the mobile app is out of the repo-native build contract.
  - Document native TAuth client placeholders in the tracked TAuth env templates.
  ### Resolution
  Replaced the default Expo scaffold with a LoopAware operator app that signs in through TAuth native Google AuthSession/PKCE, reuses standard TAuth cookies, and reads the existing authenticated dashboard API surface for account data, visible sites, feedback, subscribers, traffic stats/trends/attribution/engagement/devices/locations, LA Sentry issues, mobile feedback app registrations, team metadata for site admins, selected-site traffic schedules, and all-sites traffic reporting. Added environment-aware Expo config for iOS and Android package IDs, custom schemes, EAS build profiles, native TAuth client placeholders, `mobile-check`, `run-ios`, `run-android`, `build-ios`, and `build-android` Make targets. CI now triggers/caches mobile changes and `make ci` runs mobile config validation and TypeScript checks. Validation passed with `make mobile-check`, `make config-audit`, `npx expo config --json`, and final `make ci` with 423 Playwright/API integration specs.
  Review follow-up registers the iOS Google redirect scheme from the configured native redirect URI, adds EAS/profile validation for that required build-time scheme, restores the missing native Google placeholders to tracked TAuth env templates so config audit can validate every compose target, keeps the mobile dashboard signed in when server logout fails, and guards selected-site/interval dashboard loads against stale responses. Validation passed with `make config-audit`, `make mobile-check`, `git diff --check`, an Expo config probe for the TAuth-style iOS redirect URI, and final `make ci`.
  Native OAuth setup follow-up applies the real iOS build-time redirect URI from the LoopAware iOS Google client plist to the EAS profiles, while the ignored local TAuth env carries the matching iOS client ID and redirect URI. Validation passed with `make config-audit`, `make mobile-check`, `git diff --check`, an Expo config probe showing the registered iOS scheme, and final `make ci`.
  Final review fix restores the tracked TAuth native Google placeholders and exports the configured iOS Google redirect URI through `make run-ios` so local dev-client builds register the same reversed-client scheme as EAS builds. Validation passed with `make mobile-check`, `make config-audit`, `git diff --check`, and Expo config probes with and without the local Makefile redirect environment.
  Local iOS run follow-up forces the Expo dev-client launch URL through `EXPO_PACKAGER_PROXY_URL=http://localhost:<metro_port>` so the simulator opens the same localhost-only Metro server that `expo start --localhost` serves instead of landing on the empty development-server launcher. Local validation confirmed Expo now emits `exp+loopaware-mobile://...url=http://localhost:8081` while `localhost:8081/status` is running and `127.0.0.1:8081/status` remains unreachable on this machine. Validation passed with `make mobile-check`, `make config-audit`, `git diff --check`, a local `make run-ios` deep-link/status probe, and final `make ci` with 425 Playwright/API integration specs.
  Native polish follow-up replaces the Expo scaffold icon with the canonical LoopAware eye mark across mobile assets, updates Expo to `~56.0.12`, pins a safe `uuid` override for a clean mobile audit, removes default Metro cache clearing, unsets inherited `NO_COLOR` for mobile and integration-test npm commands, applies repeatable generated-iOS warning fixes before local dev builds, and fingerprints native-affecting inputs so stale installed dev builds are rebuilt automatically. The signed-out restore path now treats missing TAuth refresh sessions as signed out and native TAuth misconfiguration surfaces as a readable sign-in error instead of a generic 404. Local validation confirmed `make run-ios` rebuilds and starts with `0 warning(s)`, a `localhost:8081` dev-client URL, the real logo, and no startup error. Final validation passed with `make mobile-check`, `make config-audit`, `npm --prefix mobile audit --audit-level=moderate`, `npx expo install --check`, `git diff --check`, and `make ci` with 425 Playwright/API integration specs.
  Android run follow-up makes `make run-android` self-heal malformed ignored Android native project directories by preparing native Android before `expo run:android`, moves `local.properties` creation into that preparation script, removes Expo SDK 56 Android config warnings by adding `expo-system-ui` and dropping `edgeToEdgeEnabled`, and restores native Google placeholders in tracked TAuth env examples so config audit passes. Validation passed with `make config-audit`, `npm --prefix mobile run validate-config`, `npm --prefix mobile run android:prepare-native`, `make mobile-check`, `npm --prefix mobile audit --audit-level=moderate`, `npx expo install --check`, `git diff --check`, and final `make ci` with 425 Playwright/API integration specs.
  Native fingerprint review follow-up includes build-time bundle/package and iOS Google redirect/client environment values in the local dev-build fingerprint, and passes Makefile bundle/package overrides into native build/start commands so installed dev clients rebuild when callback schemes or app identifiers change. Validation passed with env-sensitive fingerprint probes for iOS redirect, iOS bundle identifier, and Android package changes, plus `make mobile-check`, `make config-audit`, `git diff --check`, and final `make ci`.
  Config-audit CI follow-up adds the missing tracked default gHTTP env template, unignores tracked config env examples, and keeps native LoopAware Google placeholders present in both TAuth env templates so clean CI checkouts validate the same compose env set as local stacks. Validation passed with `go mod tidy && git diff --exit-code go.mod go.sum`, `make config-audit`, a clean-copy `make config-audit`, `make mobile-check`, `git diff --check`, and final `make ci`.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `.gitignore`, `.github/workflows/ci.yml`, `Makefile`, `configs/README.md`, `configs/config.tauth.yml`, `configs/.env.ghttp.example`, `configs/.env.tauth.example`, `configs/.env.tauth.computercat.example`, `tests/configs/tauth.env`, `tests/scripts/run-integration.sh`, `mobile/AGENTS.md`, `mobile/App.tsx`, `mobile/LICENSE`, `mobile/app.config.js`, `mobile/eas.json`, `mobile/index.ts`, `mobile/package.json`, `mobile/package-lock.json`, `mobile/tsconfig.json`, `mobile/assets/android-icon-background.png`, `mobile/assets/android-icon-foreground.png`, `mobile/assets/android-icon-monochrome.png`, `mobile/assets/favicon.png`, `mobile/assets/icon.png`, `mobile/assets/splash-icon.png`, `mobile/scripts/fix-ios-project-warnings.mjs`, `mobile/scripts/native-build-fingerprint.mjs`, `mobile/scripts/prepare-android-project.mjs`, `mobile/scripts/resolve-metro-port.mjs`, `mobile/scripts/validate-mobile-config.mjs`, `mobile/src/api.ts`, `mobile/src/auth.ts`, `mobile/src/config.ts`, `mobile/src/format.ts`, `mobile/src/types.ts`.
- [x] [F012] (P1) Add per-site uptime health monitoring and outage notifications.
  ### Summary
  Site managers need LoopAware to notify them when a configured customer site is completely down and again when it recovers. The first version should use server-side synthetic HTTP checks owned by LoopAware, not customer-page heartbeat JavaScript, because a page heartbeat cannot report a fully unreachable site.
  ### Product Decisions
  - Add health monitoring as a first-class site feature rather than piggybacking on feedback, traffic, or LA Sentry.
  - Use server-side public HTTP checks for MVP; do not require an embedded heartbeat script.
  - Alert only on state transitions after a configured failure threshold so transient failures do not send repeated emails.
  - Treat HTTP responses below 500 as reachable and HTTP 5xx, DNS, connect, TLS, redirect, or timeout failures as down.
  - Resolve recipients through the existing site manager/team recipient modes used by scheduled traffic reports.
  ### Deliverables
  - Per-site health monitor model, current-state persistence, transition history, and deletion cleanup.
  - Public-target validating HTTP prober with bounded timeout, redirect target checks, deterministic error codes, and no private-network probing.
  - Background manager that runs due checks, updates monitor state, and sends down/recovered Pinguin notifications.
  - Authenticated APIs for reading, configuring, and manually running a site's health monitor with team-member read access and manager-only mutation.
  - Dashboard Health tab with status, settings, recipient controls, and manual check action.
  - Operator mobile app read-only health status for the selected site.
  - README documentation and black-box/focused coverage for the feature.
  ### Resolution
  Added first-class per-site health monitoring with a persisted current monitor, transition history, public-network-only HTTP probing, scheduled due checks, manual check execution, and down/recovered Pinguin alerts. Health targets are validated as public HTTP(S) URLs, redirects are revalidated during probing, HTTP responses below 500 count as reachable, and failures are classified with stable error codes for HTTP 5xx, DNS, TLS, redirect, timeout, network, and invalid-target cases.
  Added authenticated health APIs for reading, saving, and manually checking a site monitor, preserving team-member read access and manager-only mutation. Alert recipients now share the canonical site-recipient contract used by traffic reports: manager, whole team, or selected team members. Site deletion removes health monitors and transition events.
  Added the dashboard Health tab with status summary, enablement, target URL, interval, timeout, failure threshold, recipient controls, selected-member checkboxes, and manual check action. The operator mobile app now loads and displays read-only health status for the selected site.
  Documented the server-side synthetic-check design in README, including that the health monitor does not require a customer-site heartbeat script. Validation passed with focused backend tests, API integration, UI integration, mobile checks, and final `make ci` with 444 Playwright/API integration specs.
  Review follow-up makes failed down/recovered alert delivery retryable from the persisted monitor status versus `last_alerted_status`, so a transient Pinguin send failure no longer permanently suppresses the transition alert. Added handler-level regression coverage for down-alert and recovery-alert retry without duplicate transition events. Validation passed with baseline `make ci`, `make test-unit`, and final `make ci` with 444 Playwright/API integration specs.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `README.md`, `cmd/server/main.go`, `cmd/server/routes.go`, `internal/api/admin.go`, `internal/api/origin_repro_test.go`, `internal/api/site_health_monitor.go`, `internal/api/site_health_monitor_test.go`, `internal/api/site_health_probe.go`, `internal/api/site_health_probe_test.go`, `internal/api/site_recipients.go`, `internal/api/traffic_report_schedule.go`, `internal/model/site_health_monitor.go`, `internal/model/site_health_monitor_test.go`, `internal/model/site_recipients.go`, `internal/model/traffic_report_schedule.go`, `internal/storage/database.go`, `mobile/App.tsx`, `mobile/scripts/test-api-boundaries.mjs`, `mobile/src/api.ts`, `mobile/src/types.ts`, `pkg/favicon/resolver.go`, `pkg/outbound/http.go`, `tests/specs/api-admin.spec.js`, `tests/specs/dashboard-elements.spec.js`, `tests/specs/dashboard-labels.spec.js`, `web/app/index.html`.
- [x] [F013] (P1) Integrate the shared runtime config package.
  ### Summary
  LoopAware still owns most backend runtime configuration through Viper, flags, and direct environment variable reads, while YAML only supplements the admin list. The backend runtime contract should move to one typed YAML config loaded through `github.com/tyemirov/utils/runtimeconfig`, with shell variables used only as interpolation inputs while parsing the selected YAML file.
  ### Deliverables
  - Replace Viper-backed runtime config reads with a typed YAML contract covering server address, public base URL, database, session secret, TAuth, Pinguin, notifications, and admins.
  - Keep only command structure and config-path selection in the server command; remove runtime config flags, the `ADMINS` override, and the `GRPC_AUTH_TOKEN` alias.
  - Update config templates, docs, config audit, and tests so YAML is the canonical backend runtime source and `web/config.yml` remains browser-facing only.
  - Verify valid interpolation, missing interpolation values, unknown YAML fields, missing required values, removed env overrides, and the real command/config path.
  ### Resolution
  Added `internal/serverconfig` as the LoopAware-specific typed YAML contract backed by `github.com/tyemirov/utils/runtimeconfig`, reduced `cmd/server` to `--config` selection plus runtime wiring, removed Viper-backed runtime reads and runtime config flags, and removed the `ADMINS` override and `GRPC_AUTH_TOKEN` alias from the backend path. Updated LoopAware config templates so backend runtime values live in YAML, added a test-specific mounted backend config, taught `config-audit` to resolve the mounted YAML with compose env placeholders, and updated docs for the new one-parse config boundary. Validation passed with focused server/config-audit tests, `make config-audit`, `go test ./... -count=1`, `make lint`, and final `make ci` with 444 Playwright/API integration specs.
  ### Changed Files
  `PLAN.md`, `.mprlab/ISSUES.md`, `ARCHITECTURE.md`, `CHANGELOG.md`, `README.md`, `cmd/configaudit/main.go`, `cmd/configaudit/main_additional_test.go`, `cmd/configaudit/main_test.go`, `cmd/server/main.go`, `cmd/server/main_test.go`, `configs/.env.loopaware.computercat.example`, `configs/.env.loopaware.example`, `configs/README.md`, `configs/config.loopaware.yml`, `go.mod`, `go.sum`, `internal/serverconfig/config.go`, `tests/configs/config.loopaware.yml`, `tests/configs/loopaware.env`, `tests/docker-compose.yml`, `tests/helpers/config.js`.
- [x] [F014] (P1) Publish operator mobile builds to Apple and Google.
  ### Summary
  The operator mobile app has build targets for iOS and Android, but LoopAware does not expose the store-submission targets needed to upload completed packages to App Store Connect/TestFlight and Google Play.
  ### Deliverables
  - Add Makefile targets for iOS, Android, and combined mobile package submission.
  - Build and publish from local iOS IPA and Android AAB artifacts instead of EAS Submit.
  - Keep Apple and Google credentials outside the repository while documenting the required operator inputs.
  - Extend mobile config validation so CI fails if the submission contract drifts.
  - Document the mobile publishing runbook alongside the existing release/publish/deploy flow.
  ### Resolution
  Replaced the EAS submission contract with standard local store publishing. iOS now builds a local Xcode App Store Connect IPA from the Expo prebuild output, writes a hash-checked IPA manifest, and uploads with `xcrun altool` using App Store Connect API-key inputs or an Apple ID app-specific password. Android writes a signed AAB build manifest with the R8 mapping sidecar and publishes through the Google Play Android Publisher API using Google Application Default Credentials. A follow-up replaced manual iOS build-number and Android version-code inputs with one UTC CalVer release timestamp: the native user-visible version is `YYYY.M.D`, while the internal iOS build number and Android `versionCode` are generated from seconds since `2020-01-01T00:00:00Z`. A Google Play follow-up mirrored the Kamu release identity contract by adding the tracked Android release identity and using its `loopaware` Google Cloud project as the default quota project. The release follow-up wires `make release` to upload both iOS and Android native builds after the GitHub Release verification step, with explicit skip flags for intentional partial releases. Review follow-up made Android AAB builds require the real upload keystore and verify its certificate against the tracked release identity, completed the required `altool --upload-package` metadata, and passed direct `make submit-ios` App Store Connect defaults into the submit script. Removed `mobile/eas.json`, updated the Makefile targets, extended mobile config validation to reject EAS submission drift and manual version-code drift, and documented the new Apple/Google operator inputs in README. Baseline validation passed with `make ci` before edits; final validation passed with focused mobile checks, CalVer submit-default probes, Android publish dry runs, the review follow-up `make mobile-check`, and final `make ci`.

  Current contract note: Superseded by B039 and B042. Release builds both signed store artifacts; publish preflights both providers before either upload and does not accept partial-release skip flags.
  ### Changed Files
  `.mprlab/ISSUES.md`, `PLAN.md`, `CHANGELOG.md`, `README.md`, `Makefile`, `scripts/release.sh`, `mobile/android-release-identity.json`, `mobile/app.config.js`, `mobile/scripts/build-android-bundle.mjs`, `mobile/scripts/build-ios-archive.mjs`, `mobile/scripts/mobile-calver-version.mjs`, `mobile/scripts/publish-android-play.mjs`, `mobile/scripts/submit-ios.mjs`, `mobile/scripts/validate-mobile-config.mjs`.


## Planning

- [ ] [P006] (P2) Decide how pricing plans map to product capabilities.
  Evidence: `/pricing` lists Subscriber CSV export as a Pro feature and Custom widget styling and removal of Powered by LoopAware branding as Business features. Every account can export subscribers and style the widget, the widget shows Built by Marco Polo Research Lab, and the application enforces no plans.
  Goal: Decide whether to enforce plan limits in the product or to limit the pricing copy to differences that apply. File the resulting implementation issues.

- [x] [P005] (P1) Trace public client addresses through the live traffic proxy chain.
  The tyemirov.net thirty-day export inspected on November 19 contains 192 page views with only three distinct private network addresses in the IP field.
  This prevents independent public-address analysis of location and visitor identifier churn.
  Inspect the selected runtime's immediate proxy peer, trusted proxy configuration, and forwarded headers.
  Identify the owning application or Gateway boundary and the required correction from live evidence.
  Resolution: Live Docker network, container environment, and adapted Caddy route inspection confirmed the application-owned trusted CIDR mismatch. B178 owns the correction. Caddy has no upstream trusted-proxy override and uses standard forwarding-header replacement.


- [x] [P004] (P1) Plan mobile avatar, site filter, and overview navigation changes

  Goal:
  Define the implementation sequence for the mobile comments supplied on October 29, 2026.

  Evidence:
  - The supplied screenshot shows an empty avatar circle and a site filter below the `SITES` row.
  - F018 defines the account image and email initial behavior.
  - F020 and `README.md` currently specify a separate row for the open site filter.
  - `mobile/App.tsx` gives `account.avatar.url` directly to the native image loader.
  - `internal/api/auth.go` can return a relative `/api/me/avatar?v=...` address for an account photo.
  - `internal/api/admin.go` requires an authenticated account for that image endpoint.
  - The backend supplies an inline SVG image when the account has no photo.
  - The overview cards are static views. The destination tabs and selected-tab state already exist.

  Decisions:
  - Use the existing account photo contract and existing dashboard tabs.
  - Put the open site filter between `SITES` and the search icon in one row.
  - Make each complete overview card a button for its corresponding tab.
  - Keep the selected site and traffic interval when a card opens a tab.
  - Keep zero-count cards available. Health and Sentry cards open their tabs when collection is off or unconfigured.

  Destination map:
  | Overview card | Destination tab |
  | --- | --- |
  | Feedback | Feedback |
  | Subscribers | Subscribers |
  | Visits, including unique visitors | Traffic |
  | Health | Health |
  | Sentry | Sentry |

  Implementation sequence:
  1. Reproduce the avatar failure through the real app entry point and a local authenticated image endpoint.
     Examine the relative address, session cookies, response format, and native image result.

     Normalize image addresses once in the mobile account adapter against the configured API base URL.
     Keep query parameters and supported absolute or inline image addresses.
     Show the email initial while the image loads, when no photo exists, or when the image fails.
     Include the current inline SVG response in the no-photo acceptance case.
     Reset image state when the account or image address changes.

     Verify that sign-out and account changes remove the previous account image.
     Prevent display of another account's photo after late responses or cache reuse.
     Change backend behavior only when a reproduced defect requires that change.
     File each reproduced defect as a separate BugFix issue before implementation.
  2. Change `SitesRail` so the filter occupies the flexible space inside `sitesHeading`.
     Keep the label and search icon visible. Let the input shrink to the available width.
     Keep clear, focus, keyboard, matching, and selected-site behavior from F020.
     Reserve the row height so search does not move the site cards downward.
     Keep the clear control reachable and preserve the existing 44-point minimum touch area.

     Record this layout change as an Improvement before implementation.
  3. Pass the existing tab-selection command through `DashboardTabContent` to `OverviewSection`.
     Give the overview cards typed destination actions through `StatGrid`.
     Keep other `StatGrid` instances informational.

     Expose each action as an accessible button with its destination and current value.
     Give each card a distinct accessible name, such as `View feedback`, to distinguish it from its tab.
     Show the selected destination tab and its content after activation.
     Dismiss the keyboard and give accessibility focus to the destination heading.
     Reveal a selected tab when it is outside the visible part of the horizontal tab bar.
     Record this navigation capability as a Feature before implementation.

  Validation:
  - Add public app-flow regressions before each production code change.
  - Confirm each new regression fails because the required behavior is absent.
  - Cover relative image URLs, authenticated image loads, image failures, account changes, and email initials.
  - Include session expiry, the actual inline SVG response, and delayed image completion after an account change.
  - Cover filter open, clear, close, empty results, site selection, and unchanged row placement.
  - Compare the site-card rail position before and after search opens at the same viewport and text size.
  - Cover all five card destinations, zero counts, selected-site preservation, and traffic-interval preservation.
  - Activate each card through its distinct accessible name. Verify destination content and the selected tab.
  - Run `make mobile-app-flow-check` during each interface change.
  - Run `make mobile-check` for account-boundary tests and mobile type checks.
  - Verify actual image rendering, row placement, keyboard behavior, and card actions in an iOS simulator.
  - Verify the shared controls in an Android emulator.
  - Include narrow screens, large text, Light, Dark, and account-menu access.
  - Use `make mobile-source-staging-check` to verify the captured application source.
  - Update the mobile sections in `README.md` with the implemented behavior.
  - Run `make ci` once after the final application change at the stack completion checkpoint.
  - Close each implementation issue after its required documentation and code validation pass.

  Assumptions:
  The relative image address is a source-backed failure candidate. The supplied account session has not been inspected.
  A native image check must establish whether session delivery or image format also contributes to the failure.
  The plan covers the mobile app shown in the screenshot.
  The primary agent owns implementation and completes the issues in sequence.

  Planning status:
  Source inspection and independent architecture review passed.
  The plan includes the six review corrections for image delivery, no-photo behavior, action selection, navigation, layout measurement, and issue classification.
  The owner authorized implementation on October 29, 2026.
  B158, B159, I051, and F021 are resolved after code and native validation.

  Validation results:
  The changed prose passed the scoped mechanical language check and producer language review.
  The full tracker retains 496 findings in unchanged text.
  Governor reported the same existing `.mprlab/POLICY.md` template difference before and after the plan change.
  `git diff --check` passed.

  Changed files: `.mprlab/ISSUES.md`.

  Implementation result:
  The avatar, inline site filter, and overview card navigation are implemented.
  Final `make ci` passed with the installed versioned Gateway `v7.0.9` executable selected through `MPRLAB_GATEWAY_EXECUTABLE`.
  The runtime reported platform `darwin-arm64` and source commit `db1c8d202487359c652aba5175d67d4f10089a59`.
  Audits, builds, lint, type checks, Go tests, race checks, and mobile contracts passed.
  All 58 mobile app-flow cases, 29 publication policy cases, and 475 browser/API cases passed.
  B160 and B161 record separate existing defects outside this implementation scope.

  Review:
  Agent `/root/review_mobile_plan` used role `mpr-architect`.
  Requested model and effort: `gpt-6-astra`, `high`. Reported model: `gpt-6-astra`.
  The fixed role supplied the effort. Separate runtime effort confirmation was unavailable.
  The review found no remaining defects in the implementation.

  Implementation changed files:
  `mobile/App.tsx`, `mobile/src/api.ts`, `mobile/src/avatar.ts`, `mobile/scripts/test-app-flow.mjs`, and `mobile/scripts/test-api-boundaries.mjs`.
  Documentation: `README.md` and this tracker.

- [x] [P003] (P1) Define LoopAware adoption of shared MCP authorization.
  Goal:
  Convert the shared MCP outline into a LoopAware-specific implementation contract.
  Requirements:
  - Inspect released utils, current authentication, resource access, and deployment declarations.
  - Define identity links, tool schemas, scopes, protocol policy, and sequential implementation steps.
  - Exclude migrations of previously implemented repositories.
  Deliverables:
  - Durable contract in `.mprlab/MCP-ADOPTION.md` and implementation issue F017.
  Validation:
  - Verify source evidence and package availability without changing application dependencies.
  - Obtain independent architecture review and complete changed-document checks.
  Resolution:
  The detailed contract defines identity links, six read-only tools, OAuth policy, routing, and source acceptance.
  The package manager confirmed released utils v0.19.1 contains `mcpauth`.
  Independent architecture review found no remaining plan blockers.
  Changed prose and issue entries passed scoped document checks. `git diff --check` passed.
  Governor retained twelve existing template differences. This task added no differences.
  F017 owns implementation. Application code and dependencies remain unchanged.
  Changed files: `.mprlab/MCP-ADOPTION.md`, `.mprlab/TERMINOLOGY.md`, and `.mprlab/ISSUES.md`.

- [x] [P002] (P1) Select the portable LoopAware mobile release scope.
  Goal:
  Release the aggregate collector through the canonical lifecycle without dependence on machine-local signing credentials.

  Evidence:
  - The selected manifest includes the backend, website, React Native package, and LoopAware mobile applications.
  - The Android builder reads upload credentials from a default path below the operator home directory.
  - The iOS builder reads a default keychain and password file below that directory.
  - The private deployment environment has no mobile signing assignments.
  - The iOS release builder invokes Expo prebuild. The current Expo guide requires native preparation before release.
  - The release decision for F016 selects `v1.1.0`. The React Native package still declares `1.0.2`.

  Proposed implementation:
  - Keep private signing inputs in ignored repository files and the canonical environment file.
  - Preserve the Android upload identity and Apple application identity.
  - Construct a temporary signing session from the repository inputs.
  - Prepare native projects before release and record the source identity.
  - Build those inputs through the generic Gateway mobile build adapter.
  - Align the package version with the authoritative release decision.
  - Verify portability in an isolated repository copy before store artifact production.

  Decision:
  - On September 8, 2026, the owner selected the portable mobile migration for the current LoopAware rollout.
  - I040 owns implementation and validation. F016 source validation is complete.

*do not implement yet*

- [x] [P001] (P1) Define restricted analytics for child-audience applications.
  Goal:
  Identify the LoopAware changes required by Allergy Wheel's selected audience and automatic analytics.

  Deliverables:
  - Reviewed the pixel, collector, request logger, persistent models, reports, and retention code.
  - Recorded the proposed contract in `.mprlab/CHILD-AUDIENCE-ANALYTICS.md`.
  - Filed F016 for the complete restricted analytics capability.
  - Separated LoopAware implementation from Google Analytics, fonts, parent feedback, and native verification.

  Validation:
  - Verified source evidence against commit `11c4b6fda3f4a24a3be54870edefa451ff478d9e`.
  - Reviewed current official Google, Apple, and FTC requirements on September 8, 2026.
  - The plan does not establish implemented behavior, legal compliance, or store approval.
