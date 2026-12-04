# Independent tabs and mixed trails — iOS simulator evidence

[Draft #1543](https://github.com/seed-hypermedia/seed/pull/1543) · [Tested source](https://github.com/ion-lion/seed/commit/a7f4a1f2820b717c9a4b9456d49e28826ded6528) · [Earlier recents results](https://github.com/ion-lion/seed/blob/97f05513b2c777d9bb3cc7bcb18a753f2ade48b1/RESULTS.md)

On December 4 the Clipper standalone iOS simulator run used synthetic loopback sites, the mobile-exact checkout at `d797ecc` plus the then-uncommitted integration, and Exact `94b8671f70fe2e25b307a40e7fce66dc27c9f802`. All 12 files in [SOURCE-SHA256](SOURCE-SHA256) matched their Git blobs at `a7f4a1f` (paths relative to `frontend/apps/mobile-exact`). The exercised installation matched all 14 bundle files. A later standalone build from the same product source matched its own installed package but was **not bit-identical** to the exercised build. This is not a release build attestation.

| Before leaving Alpha | After Back to Alpha |
|---|---|
| ![Scrolled Seed document](alpha-scrolled.png) | ![Same visible synthetic paragraphs after Back](alpha-back.png) |

The first tab crossed Seed → redirected web → Seed. Alpha's captured native offset was 410; paragraphs 10–27 appeared again on Back. The run kept that tab on the guest with Forward available and opened Independent notes in another tab. Termination did not alter the saved file. On relaunch the second tab was selected; switching back reopened the committed guest URL (including encoded query and fragment) with its native authority label. Forward reached Beta. Saved renderer kinds, Seed servers, addresses and cursors were asserted. Reopening reconstructs state, not byte-for-byte JSON after a fresh load intent.

[11.8-second recording: relaunch → switch → Forward](relaunch-switch-forward.mp4) (H.264, 402×874; transcoded from the simulator capture). [Relaunched](relaunched.png) · [Tabs](tab-picker.png) · [Resumed guest](resumed-web.png) · [Beta after Forward](beta-forward.png). [Media hashes](MEDIA-SHA256).

**Results:** 23 targeted Bun tests; 2 new and 5 neighboring iOS Contract cases; final standalone mixed-trail journey passed. Retries: single-label localhost failed address validation, dotted localhost missed reader assertions; the final Contract fixture used numeric loopback. Two device attempts incorrectly required stable whole-file bytes and then field order after relaunch. Two neighboring reader cases assumed route-stack Back; the final cases press visible trail Back and retain title assertions. No full legacy suite or VoiceOver pass. Native web restores a committed URL, not WebKit history, forms or guest scroll. No general semantic-anchor or focus restoration claim.

Reproduce on a dedicated empty simulator in `frontend/apps/mobile-exact`: `bun tools/test-tab-history.ts --sim "$EXACT_SIM"`; install with `bun exact.mjs ios --sim "$EXACT_SIM"`, then run `AGENT_DEVICE_HEADLESS=1 TRAIL_EVIDENCE=/new/path python3 tools/test-trail-device.py` with `EXACT_SIM` exported. Do not use browsing data you need to retain. No raw device logs, browsing databases or environment dumps are included.
