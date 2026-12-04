# PR #1542 — curated reviewer evidence

Product head: `6dca387b8ce1b86063519643fb43cdf72dba7c18`.
Paired Pin baseline: parent `b7182f721dcb4513caeae5b56a199e72c8106738`, **not main**.
PR base: `8f098e9849cfa7f151973407467cfec6b6ff9e8b`.
This evidence-only orphan commit contains media, outcome excerpts and synthetic measurements only; no product/source files, keys or private app data.

## Recording
`two-home.mp4` is the unchanged verified 67.30-second H.264 720×1566 recording from the exact-head standalone iOS simulator app. `two-home.gif` is its complete same-speed 320-pixel-wide, 6 fps, silent looping derivative (no omitted time ranges). The journey pins synthetic Trail A/B origins, relaunches and reopens their homes, checks large text/dark mode and removes pins/restores site-home preference. GIF frame quantization may round duration slightly. This is an **after-only demonstration**, not a fabricated same-content main comparison, and not a physical-device or VoiceOver activation recording. Localhost fixture addresses are not live reviewer links.

Source MP4 SHA-256: `90d4d915018ba44848af70c5836454764af7af5fb439bd4bd008fed86137d906`.
Source checksum was checked against the original recorded SHA256SUMS before conversion.
Installed app executable SHA-256: `afb489e6dc432ee7dc8062197e14322637599da1dbc2926ba12fc4c8a40779cd`; Info.plist: `17f78c07df18a0a5e17cb61933c677974dd8009687b5b6b920712ba8ce47620d`. Recorded hashes remained unchanged across later native reruns.

## Paired before/after
Existing recorded runs, not rerun for publication. The new assertions against parent production code: 3 passed / 11 failed (14 tests); head: 15 passed / 0 failed (adds a malformed-content case). Both outcomes are included, with generated source excerpts omitted. Full exact-head Bun: 255 passed / 0 failed / 24 files. Native contracts: 2 gateway/two-site + 7 start/open/activity + 12 reader + 13 identity/Me = 34 passes. Compiler, standalone build/reinstall and changed-file formatting passed, with two existing compiler warnings retained in the results summary.

## Native timing and accessibility limitations
First delayed-Pin rerun failed its pending-state assertion: XCTest's repeated 60-second animation-idle waits outlasted the 15-second request timeout. The unchanged retry passed success and failure after popping the original entry and reopening the identical URL; gated fixture holds were 7.555s / 7.587s, with stale-reply rejection and fresh-operation controls. Both outcomes and both fixture event logs are kept. This is a flaky first attempt, not an all-green first pass or proof of cancellation/overall latency.
Actual simulator VoiceOver speech and forward/back focus navigation passed. Setup/transitions/native taps used VoiceOver off; the earlier activation probe failed. VoiceOver activation remains unverified. Do not read the passing focus test as an activation or complete accessibility pass.

## Cost measurement
Before/after cost summary JSONs are unchanged exports. Same synthetic rich fixture and exported checkPin/loadDoc functions on Clipper, Apple M5 Pro arm64, Bun 1.4.2; 5 fresh processes per size/delay cell, 30 per revision. No real HTTP. Empty / rich (248 blocks, 120 children, 200 query rows) / rich×4 (992 blocks, 480 children, 800 rows): cold Pin requests 3/140/536 before, 2/2/2 after. With mocked 25ms fetch delay, median cold milliseconds 81.875/143.947/159.236 before, 55.183/55.241/55.960 after. After no-delay medians 0.762/0.801/1.338ms. Peak delayed rich/rich×4 fetch concurrency 89/341 before and 1 after. Repeat explicit Pin still makes two fresh requests; first subsequent full reader open performs 3/140/536 requests, with all content retained.
JSON warmOpen means the first reader open after verification, not a cached full page; warmRequests sums repeat Pin plus that first open. Root download/parse cost still scales with size. Redirect resolution caps Resource requests at ten plus one config request. Per-request timeout is not an overall deadline. No image transfer, TLS, backend cost, physical-phone or native-network latency measured.

Outcome files are deliberately curated excerpts, not raw bundles. Test counts are recorded results; no tests, builds, simulator, lane or preview were started for this publication. Source and reproduction commands remain in the PR product branch; this branch publishes evidence only.
