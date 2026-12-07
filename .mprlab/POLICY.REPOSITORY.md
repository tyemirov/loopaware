# Repository Policy Sections

## Selected Manifest Contract

Apply this section when the task changes or validates a selected application manifest.

- Keep the selected application manifest versionless.
- Keep `owner`, `release`, and `lifecycle` as the required baseline fields.
- Use the fixed `artifacts`, `publications`, and `targets` catalogs.
- Use explicit identity lists and ordered command lists.
- Declare CI and execution policy in the selected manifest's `lifecycle` field.
- Apply the current iOS baseline below and validate the selected manifest against the installed Gateway schema.
- A field added to an existing shape must be optional.
- A field added to an existing shape must have one canonical default.
- Normalize that default before manifest identity calculation.
- Add a declaration kind only with one closed shape.
- Reject unknown fields and `schema_version`.

### Current iOS Baseline

The operator selected a fresh iOS contract on September 10, 2026.
Previous iOS adapter acceptance does not constrain this contract.

- Require `build_system: local` and a repository-relative `.mjs` path in `build.ios`.
- Build and sign iOS artifacts locally through the shared native builder.
- Publish the sealed IPA through the shared App Store Connect adapter.
- Reject iOS `.sh` adapters, Xcode Cloud requests, and cloud publication receipts.
- Do not add compatibility dispatch, obsolete aliases, or migration requirements for the removed iOS contract.
- Preserve the declared TestFlight or App Store destination and its export restriction.

This baseline does not authorize removal of stored releases, credentials, or deployment state.

## Static Website Hosting

Apply this section to deployment or publication work for a browser frontend.

- Use GitHub Pages as the production host for each deployable browser frontend.
- Declare the browser frontend with a `targets.github_pages.sites[]` declaration in `.mprlab/deploy/resources.yml`.
- Use `gh-pages` as the publication branch.
- The GitHub Pages repository can differ from the application repository.
- Keep API and service routes on hostnames that differ from the website hostname.
- Reserve the GitHub Pages domain and its `www` hostname for GitHub Pages.
- Treat a container as an artifact source only when its static output goes to GitHub Pages.
- Verify publication through the public website and `/.mprlab-release.json`.
- Run the Governor check after each selected manifest change and before each release, publish, or deploy operation.

## Gateway Lifecycle Execution

Apply this section when the repository uses the selected-manifest lifecycle or owns Gateway infrastructure operations.

- Use the installed `mprlab-gateway` runtime for application and infrastructure operations.
- Use `make deploy` for the complete application lifecycle.
- Use `make release` for preparation or `make publish` to finish at verified publication.
- Pass the selected application Git root through `--app-root`.
- Use `MPRLAB_GATEWAY_EXECUTABLE` for an explicit installed command.
- Preserve application source validation, release policy, resource ownership, private inputs, and sealed receipts.
- Keep each operation and its child calls on one captured runtime package and dependency environment.
- Keep Gateway inventory and private config under `MPRLAB_GATEWAY_OPERATOR_ROOT`.
- Use `$HOME/.config/mprlab-gateway` as the default operator root.
- Select an explicit version with `mprlab-gateway install --version <version>` to change the active runtime.
- Keep installation, application operations, and operator-controlled production activation as separate gates.
- Repeat the same lifecycle command after correcting a failure. Gateway owns reconciliation and local pipeline cleanup.

## Manifest Environment Resolution

Apply this section to Gateway lifecycle operations that use a selected manifest.

- Set `environment.source` to a literal path whenever the manifest references variables. Resolve relative paths from the application Git root.
- Resolve public variable references and private input assignments exclusively from the selected file.
- Allow a literal-only manifest to omit the source. Require any explicitly selected file to be readable.
- Capture the file once during manifest admission. Keep a separate capture for each application and reuse it throughout that application's lifecycle.
- Validate the whole selected manifest before CI, builds, host contact, or provider calls. Report missing names and their manifest locations.
- Validate every selected manifest before application-set effects. Check readiness against the selected resources and their declared dependencies.
- Use the ordinary process environment for native tools and other process context. Use provider-native credential stores where the Gateway provider contract permits them.
- Keep captured private values outside command arguments, logs, public artifacts, plans, receipts, and state documents.

## Repository Guide Requirements

These guides retain repository-specific product or operational contracts.
Preserve those contracts during shared-governance updates. Apply current agent procedures from the core policy.

- Read and retain `.mprlab/AGENTS.APPLE.md` for its task-specific scope.

## Repository CI Requirements

Implementation and shared-contract changes require final full CI. Use equivalent passing pull request CI for the same state or run the repository CI target locally.
For read-only audits, use source inspection. For documentation-only changes, run the applicable document and repository checks. For changes confined to `.mprlab/`, run the Governor consistency check and `git diff --check`, and review changed prose.
