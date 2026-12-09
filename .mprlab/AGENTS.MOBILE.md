# AGENTS.MOBILE.md

## Scope

This guide gives mobile client rules for iOS and Android applications.

Use it for native projects, React Native, Expo, app stores, mobile authentication, purchases, notifications, deep links, and platform code.

Obey root `AGENTS.md` and `.mprlab/POLICY.md` for shared workflow and confident-programming rules.

## Principles

- Treat mobile as a first-class product surface, not a browser clone.
- Preserve one canonical mobile contract for each workflow. Do not add legacy aliases, compatibility storage reads, or platform fallback behavior unless the product contract explicitly requires it.
- Validate at mobile boundaries and keep screens/components focused on rendering validated state and emitting user intent.
- Represent platform capabilities as explicit typed objects or closed action sets instead of scattering unrelated `Platform.OS` branches.
- Make iOS and Android divergence visible in named adapters, config, tests, and issue notes.
- Keep native/generated artifacts and source-owned configuration separate.

## Boundary Validation

Validate once at these edges:

- API responses and mobile backend clients.
- App configuration and environment manifests.
- Deep links, universal links, app links, and OAuth callback URLs.
- Auth session results, token exchanges, refresh paths, and sign-out flows.
- Secure storage reads and writes.
- Push notification payloads, permissions, and registration tokens.
- In-app purchase products, receipts, entitlement payloads, and restore flows.
- Clipboard, camera, photos, files, contacts, location, and other device APIs.
- Native module responses and bridge payloads.

After validation, core mobile state and UI code must use domain values, not raw payload maps.

## State And Storage

- Store secrets and tokens only in platform secure storage.
- Do not use generic local storage for credentials, refresh tokens, purchase receipts, or private auth state.
- Keep persisted shapes current. If a persisted schema changes, write a bounded migration into the current schema and remove compatibility bridges after migration.
- Do not fabricate empty user, entitlement, subscription, token, or config objects when a boundary payload is invalid.
- Keep cache invalidation and refresh behavior explicit.

## Platform Boundaries

- Keep platform-specific behavior in named adapters or modules.
- Do not use inline conditionals that mix iOS, Android, and shared business logic in screens.
- Name platform differences in tests and documentation when behavior legitimately diverges.
- Keep permissions, entitlements, associated domains, URL schemes, intent filters, and store identifiers aligned with checked-in config.
- Accept simulators, emulators, and automated browsers for device validation. Report store, OAuth, notification, and production callback evidence separately.

## Build And Store Publication

- For iOS release builds, use the native iOS contract in `.mprlab/AGENTS.APPLE.md`.
- Build each Android store artifact with the native toolchain on an operator-controlled build host.
- Seal each Android artifact before publication to Google Play.
- Keep release and publication commands in repository Make targets or package scripts.
- Publish only the sealed IPA to App Store Connect.

## UI And UX

- Screens must receive validated state and call explicit commands.
- Keep loading, error, empty, offline, unauthorized, and entitlement-required states explicit.
- Do not use silent retries or hidden fallbacks that show a false successful state.
- Handle safe areas, keyboard movement, orientation, accessibility labels, dynamic type, and reduced-motion settings intentionally.
- Keep destructive, purchase, auth, and permission actions explicit.
- Obey the binding [automatic data updates and persistence](AGENTS.PRODUCT.md#automatic-data-updates-and-persistence) principle in every interface style.
- Give each custom control an accessibility label.
- Give each control a touch target of at least 44 by 44 points on iOS and iPadOS, and 48 by 48 density-independent pixels on Android.

### Interface Style

Each mobile application uses one primary interface style.
Declare the style in root `AGENTS.md`, outside the MPR Lab governance block. The normalizer replaces the text between the `<!-- BEGIN MPRLAB-GOVERNANCE -->` and `<!-- END MPRLAB-GOVERNANCE -->` markers. The declaration can name screens that use the other style, such as settings or account screens.

- `native`: The application looks and behaves like the platform's built-in applications. Apply Native Navigation And Controls.
- `artistic`: The application uses its own visual design. Apply Artistic Navigation And Controls.

When root `AGENTS.md` declares no interface style, treat the style as an open product decision. Ask the user before a change to navigation chrome, controls, or visual design.

### Native Navigation And Controls

Apply this section to screens that use the `native` interface style.

- Use the platform's navigation bars, toolbars, menus, sheets, and standard controls.
- Do not build custom headers, tool rows, or buttons that copy system components.
- Put each action in the platform's standard position for its role. Let the platform draw, order, and adapt the controls for each OS version.
- Present a task that opens over a list or library, such as an editor or a composer, as a modal.
- Use a navigation bar Back control only for hierarchical navigation.
- Close each modal, including sheets, with the platform's standard close control, such as the system close button on iOS 26 and later.

### Artistic Navigation And Controls

Apply this section to screens that use the `artistic` interface style.

- Custom navigation chrome, typography, illustration, motion, controls, and transitions are permitted.
- Keep system Back, dismiss gestures, safe areas, and accessibility settings working.

### Modal Editors

Apply this section to modal editors in every interface style.

- Give a modal editor one close control and no save control.
- Do not label the close control Cancel or give it a discard meaning. The close control saves the edits.
- Save the edits on every dismissal of a modal editor before the modal closes. Dismissals include the close control, dismiss gestures, and system Back.
- When the save fails, keep the modal open with the edits and show the failure.
- When the editor has no unsaved edits, close the modal without a write.
- Treat edits in a pending write as unsaved edits. Wait for that write to complete before the modal closes.
- Do not show a discard confirmation. Give the user a way to revert edits, such as Undo, and a way to revert all unsaved edits in one action, so that the modal can close without a write after a failed save.
- When another application presents the editor and owns its completion, such as the Photos app for a Photos editing extension, use that application's controls. The rules above do not apply to that editor.

## Testing And Validation

- Apply the proportional test sequence in `.mprlab/POLICY.md`. Use integration tests for the changed public contract.
- Use dependency injection for integration scenarios that are difficult to reproduce.
- Keep the product logic under test real.
- Prefer tests through mobile entrypoints, mobile backend clients, config validators, and app-flow harnesses.
- Use `.mprlab/POLICY.md` for validation.
- During the change, run the smallest mobile target that validates the changed contract.
- Validate auth, deep links, purchases, secure storage, notification permissions, and API contract parsing at their boundaries.
- When touching iOS or Android generated/native projects, run the platform-specific prepare/build command documented by the repo.
- Use simulator, emulator, or automated-browser results as sufficient device acceptance. Report production operations separately from code and device validation.
- Cover each close outcome of a modal editor in unit tests: edits saved, a failed save that keeps the modal open, and a close without a write. Cover each dismissal path that the editor handles: the close control, dismiss gestures, and system Back.
- Select a simulator or emulator check of navigation bars and toolbars when offscreen test views cannot create them.

## Review Checklist

- [ ] Boundary payloads are validated once and converted to domain values.
- [ ] Screens render validated state and emit explicit intent.
- [ ] Screens follow the interface style that root `AGENTS.md` declares. Screens that use the `native` interface style use platform navigation, toolbars, and standard controls instead of custom copies.
- [ ] Every dismissal of a modal editor saves its edits, except in an editor that another application owns. Unit tests cover each close outcome and dismissal path.
- [ ] Secrets use platform secure storage only.
- [ ] Platform-specific code is isolated in named adapters.
- [ ] iOS and Android differences are explicit and tested or documented.
- [ ] Native/generated files were changed only through documented ownership paths.
- [ ] Store publication uses the accepted platform build.
- [ ] Repo-native mobile validation passed or blockers are documented.
