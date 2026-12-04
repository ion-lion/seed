# Integrated recents validation — 2026-12-04

Scope: only `~/Code/read13-integrated/frontend/apps/mobile-exact`; no reviewed-checkout edits, staging, commits, pushes, PRs, external posts, or toolchain source edits. Exact checkout HEAD matches exact.rev `94b8671f70fe2e25b307a40e7fce66dc27c9f802`; base integrated HEAD `2b57ffc159ae5e3eda89dd1f4430e3a0d4fb5be6` plus uncommitted diff. Installed bundle `media.hyper.seed`; Ion Seed Exact simulator `032E400E-A0D2-479F-9D3F-A3ABB3B5991F`, iOS 27.0.

## Repairs
- Compiler rejected persisted record arrays and a direct call as a task body. Recents now use a queued source mutation and explicit `seed-read-recents` local store grant; task uses `after(1, readRememberDoc)`.
- Source keeps at most 32 records, exact suffixes, renderer + Seed-server identity, deduplicates HM/service-qualified reopening, propagates storage failure, supports clear. Failed/corrupt storage offers a visible error and clear recovery.
- Web recents accept settled native `currententrychange` and `navigatesuccess`; provisional, stale-id, inactive-entry, and failed navigation callbacks cannot record. URL/id dedup means title/icon-only updates do not reorder the visit. Guest title is never a trusted recent label.
- Added real local-fixture iPhone regression cases and an installed-app WKWebView journey. A synthetic `/hm/fixture-A/...` URL was correctly rejected by product validation; fixed the fixture to its registered-site `/notes` URL rather than weakening validation.

## Successful runs
Use `source ~/.zshenv`, from the integrated mobile directory, then `direnv exec ~/.config/seed-exact ...`.
- `bun exact.mjs contract build app.contract --json`: exit 0 (`compiler-final.log`). Existing unrelated warnings: positional key in me.contract and platform accent-color warning.
- `bun test src tools/test-server`: **270 passed, 0 failed, 1357 assertions**, 25 files (`bun-final.log`). Includes 12 new recents store tests.
- `bun exact.mjs contract test FILE` for all 13 root `*.test.contract`: all compile, exit 0 (`test-syntax.log`). `--json` is not accepted by this subcommand; output is already JSON.
- `bun exact.mjs ios --sim "$EXACT_SIM"`: integrated native build/install succeeds (`device-build.log`).
- `bun tools/pinned-sites/test-ios.ts --sim "$EXACT_SIM"`: **7 native Contract cases pass**, 0 fail (`local-ios.log`, enuc job `read13-integrated-local3`). Covers unsigned no-home launch, full Seed URL, reopen/reload, clear, failed document exclusion, identity/pin preservation, 32 cap/newest-first/dedup, separate site destinations.
- `python3 tools/test-recents-device.py`: **6 native journey checkpoints pass** (`device.log`, enuc job `read13-integrated-device2`). Seed query/fragment; cross-origin 302 saves final URL only; guest-title spoof rejected; web exact URL survives real relaunch/reopen; same-document pushState creates exact new recent; failed later navigation keeps Share disabled despite delayed title/currententrychange; abandoned provisional load absent; clear survives real relaunch.
- `git diff --check`: clean. Changed TypeScript formatted with existing Prettier, repo settings minus unrelated Tailwind plugin (not installed in this isolated checkout).

## Changed-screen evidence
All screenshots are actual simctl captures of the installed integrated app, not mock images:
- `new-tab-empty.png`
- `seed-and-web-recents.png` — synthetic Seed and redirected web visits shown together
- `validated-recents.png` — after same-document/failure/abandonment checks
- `cleared-after-relaunch.png`
Native AX snapshots accompany the screenshots; `screenshots.sha256` provides hashes.

## Limitations / state left behind
- iPhone simulator only, not physical hardware; no iPad, Android, web-renderer, release-signing, or full-suite claim.
- Existing tests that depend on hosted Hypermedia content were syntax-compiled, not executed; all new behavior tests use synthetic loopback fixtures. First installed-app launch honored the simulator's previously saved site-home preference; journey then chose New tab using the UI. Fresh unsigned default was separately verified with HTTPS deliberately failed.
- Simulator keyboard-minimization setting was left unchanged; native runner reports it. No keyboard/Dynamic Type/VoiceOver claim.
- Real guest navigation was exercised; this does not add open-tab/scroll restoration.
- Failed interim runs were harness issues: invalid synthetic HM principal, changing source during a test run (Exact correctly refused stale build receipts), and assuming a literal Back label. Final local/native jobs are green; native journey uses the supported `back --settle` operation.
- End state: app recent list cleared through UI, New tab preference selected; synthetic servers stopped and agent-device session closed. Exclusive simulator ownership remains with parent/user.
