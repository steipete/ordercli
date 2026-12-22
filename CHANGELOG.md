# Changelog

## Unreleased

## 0.2.6 (2026-12-22)

**Highlights:** Foodora now stops a reorder when the address override is blank instead of silently using a saved address. Glovo watch JSON stays free of terminal controls and polling errors.

- Reject blank selectors and order IDs before reading config or making requests, including empty reorder address overrides and history filters.
- Reject invalid paging, Glovo coordinates and polling intervals. Keep terminal control sequences and errors out of Glovo watch JSON.
- Update the Dockerfile frontend and pin CI actions, lint and GoReleaser versions.

## 0.2.5 (2026-12-21)

**Highlights:** Deliveroo active orders now honor `--json` and handle reordered status pages without crashing. The Chrome cookie helper includes a security update for `tar`.

- Honor `deliveroo orders --json` when using the API and handle reordered public status sections without a panic.
- Reject Glovo order IDs with trailing text instead of looking up a different order.
- Print a failed command's error once. Cobra already writes that error and the usage. Thanks @SebTardif.
- Refresh Go terminal/system modules, Node, npm, Playwright, and the cookie helper’s patched tar dependency; build with Go 1.27.5 while retaining the Go 1.27.0 minimum.
- Update Playwright to 1.66.1 and the Docker Node runtime to 26.15.1.

## 0.2.4 (2026-11-15)

**Highlights:** Protect Foodora credentials and addresses in error output, and remove temporary Chrome cookie copies after imports.

- Redact credential and address values in malformed/non-JSON Foodora errors. Thanks @SebTardif.
- Remove temporary Chrome cookie copies after successful and failed imports. Thanks @SebTardif.
- Refresh terminal/system dependencies and build with patched Go 1.27.4.

## 0.2.3 (2026-10-23)

**Highlights:** Keep Foodora sessions usable when refresh responses omit a replacement token or a later request fails.

- Keep the stored Foodora refresh token when a refresh response omits one, and save that session before the command returns. Thanks @SebTardif.

## 0.2.2 (2026-10-20)

**Highlights:** Fix certificate validation vulnerability GO-2026-6809 in release binaries.

- Security: build with Go 1.27.3 to fix certificate validation vulnerability GO-2026-6809.
- Move macOS CI and release verification to Xcode 27, preserving macOS 13 and verifying Intel CLI execution under Rosetta; add non-publishing release dry runs.
- Build with patched Go 1.27.2 while retaining the Go 1.27.0 source minimum.

## 0.2.1 (2026-09-14)

**Highlights:** macOS downloads are signed and notarized.

- Release binaries for macOS are now Developer ID signed and notarized, so direct downloads pass Gatekeeper.

## 0.2.0 (2026-09-13)

**Highlights:** Foodora gains Sweden and Czech Republic presets, Chrome cookie imports work with npm 12 native builds, and macOS binaries now require macOS 13 or newer.

- Add Sweden (`SE`) Foodora preset using `OP_SE`. (`#4`, thanks `@grenish`)
- Add Czech Republic (`CZ`) Foodora preset using `DJ_CZ`. (`#6`, thanks `@usimic`)
- CLI: add `--version` without loading or saving user configuration.
- Chrome cookies: explicitly approve native dependency builds for npm 12 and rebuild cached installs that skipped them.
- macOS: prebuilt binaries now require macOS 13 or newer with the Go 1.27 toolchain.
- Build: prefer Go 1.27.1 while retaining Go 1.27.0 source support, test both versions in CI, and update the Dockerfile frontend to 1.27.
- Dependencies: update Go to 1.27, Docker Node to 26.8.1, npm to 12.0.2, Playwright to 1.62.1, current Go terminal/system libraries, and cached Chrome cookie support to 3.0.2 with audited transitive overrides (tar 7.5.22).
- Docker: add a local image with Node, Playwright Chromium, `/data` persistence, and CI smoke coverage.
- Release: update GoReleaser archive configuration and document the automated Homebrew tap handoff.

## 0.1.0 (2025-12-20)

- Initial CLI (`login`, `orders`, `order`, `config`, `countries`)
- Rename project to `ordercli` + provider-first commands (`ordercli <provider> ...`)
- Past orders (`history` via `orders/order_history`)
- Historical order details (`history show <orderCode>`)
- Auto-fetch/cache OAuth `client_secret` from Firebase Remote Config
- OAuth token flow with refresh + MFA detection (`mfa_triggered`)
- Interactive OTP prompt + retry (TTY)
- Order tracking endpoints (`tracking/active-orders`, `tracking/orders/{orderCode}`)
- Optional Playwright interactive login (`--browser`) + Cloudflare cookie capture (e.g. Austria/mjam)
- Persistent Playwright profile support (`--browser-profile`)
- `--config` flag works (use separate config files for testing)
- OAuth `--client-id` override (e.g. `corp_android`)
- Reorder: preview by default; `orders/{orderCode}/reorder` with `--confirm` (adds to cart; address selectable)
- Deliveroo (basic/WIP): `deliveroo history` (requires `DELIVEROO_BEARER_TOKEN`)
- Deliveroo: accept numeric `order_number` values returned by the UK order history API.
- Glovo (basic/WIP): config, token session, history, active orders, order details, cart, and profile commands
- Tests: reorder + redaction regressions
