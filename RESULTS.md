# Reader link and Directory verification — 2026-12-04

Product source: `d3eb15dddf98b364c17255cd39ca490ae9ea9f2f`. Delivery head: `9b578e0e18375f499da37a7cbbf65cbb6f038713`; its final two commits are test-only. Evidence is from the existing Clipper run, not a rerun by the delivery worker. No chrome patch is included.

## Recorded journey
[Watch the 56.59-second simulator recording](journey.mp4).

Actual taps open Independent notes in tab one and Alpha in tab two. Alpha's inline ordinary HTTP link opens a WKWebView in the same app, with native insecure origin and Share; native Back returns to Alpha. Directory opens Beta on the same Seed fixture server; Back and a tab switch return to Alpha. Exactly one guest HTTP GET was observed; requested and committed URLs retain the encoded query and fragment. Only the selected trail changes, replacing its forward branch. The first tab remains unchanged, with Back/Forward disabled.

| Before leaving | After web Back | After Directory Back |
|---|---|---|
| ![Alpha](before-link.png) | ![Web return](back-from-web.png) | ![Directory return](back-from-directory.png) |

| HTTP guest | Directory | Beta |
|---|---|---|
| ![Native web origin](ordinary-http.png) | ![Directory](directory.png) | ![Beta](directory-beta.png) |

| First tab unchanged | Second tab restored |
|---|---|
| ![Independent notes](first-tab-unchanged.png) | ![Alpha restored](second-tab-restored.png) |

Saved Alpha offset is y=118 before and after both returns and switching tabs. The link marker remains present. All four centered, full-width 60%-height reader crops (1206×1573 decoded BMP) have SHA-256 `7ab010f5e0ca4bfbee02d9b6c1eb6e8a911711d8343298764b86fdf541615e2b`. This proves the reader body only, not identical full screenshots/chrome.

## Checks and provenance
- Final device-pixel journey: exit 0. Recording: 1206×2622, 842 frames, 56.586667 seconds; no audio stream.
- Local adapted iOS Contracts: **30 passed, 0 failed**. Identity 13; Activity 7; configured-service reply context 1; reader/Directory/author/retry 4; unsigned start 1; pin/recent persistence 2; mixed trails 2.
- **116 focused reader/fixture tests, 1,218 assertions** passed. Python syntax and staged diff checks passed. Scoped TS/Markdown format passed using repository settings without the unused Tailwind plugin. No repo-wide format/typecheck claim.
- Two standalone builds succeeded. Each installed file matched its freshly built manifest; product-source manifests were identical. Repackaging changed four bundle hashes, so the installations are NOT byte-identical. Final replay's executable SHA-256: `5ba7495ac59778f090ec69f9f6fad8837f8c20754e8da1140ec68cd0419735d4`.
- Cleanup verified app terminated, owned trails absent, recents/pins empty, fixture listeners stopped, clean checkout; device script did not alter identity data.

## Qualifications and failures retained privately
**Chrome remains visibly defective:** document text overlaps status/navigation controls, including Open site. This is not clean-UI approval or approval of a chrome patch. Body crop assertions deliberately exclude chrome.

An earlier AX marker-set comparison failed because one backend omitted a partially occluded row while XCTest included it. The final test instead requires identical saved offset, link marker, and actual reader-body pixels. Earlier attempts overscrolled the link or used a wrong tab-picker selector; none count as passes.

The Contracts are an explicitly adapted offline subset, not the full unadapted live suite. HTTPS app fetches are faulted; signed writes remain local and use throwaway fixtures. Config-server setup, synthetic Query includes.space and deferred initialization timing were repaired in fixtures. Reply-context expects a local 409, not a published comment. Legacy live-content/stack-Back cases are not certified.

No VoiceOver, physical device, keyboard, all-link-block-types, layout, Android or release certification. Existing Agents tab remains. No fresh build, test or simulator interaction during publication.

## Publication boundary and replay
Only these synthetic fixture screenshots, video, this sanitized summary and file hashes are published. No raw logs, AX dumps, identities, credentials or browsing-state files are included. Media retained unchanged; loopback URLs are disposable fixtures, not public demo sites. These are same-build journey checkpoints, not matched old/new product screenshots.

Replay instructions and scripts are in `frontend/apps/mobile-exact/tools/README-reading-regressions.md` at delivery head. Contracts install a test host: restore and verify standalone before device replay, and use only an allocated disposable simulator. Historical evidence and CI checks are separate from these local results.
