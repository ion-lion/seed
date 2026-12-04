# READ13 — PR #1540, exact-head iOS evidence

Tested [c92840d8f1856ae96bf38b8f13c6f85c5188d242](https://github.com/seed-hypermedia/seed/commit/c92840d8f1856ae96bf38b8f13c6f85c5188d242) from a clean `Seed-read13` checkout on Clipper. PR base: `8f098e9849cfa7f151973407467cfec6b6ff9e8b`. Exact SDK pin: `94b8671f70fe2e25b307a40e7fce66dc27c9f802`. Dedicated Ion Seed Exact simulator, iOS 27.0, 2026-12-04 UTC.

[Recording](reader-https-back.mp4) (19.68 s, native H.264 capture) and screenshots: [Hypermedia reader](reader.png) → [Open site](open-site.png) → [RFC 2606 in the embedded browser](https-page.png) → [Back to Hypermedia](back.png). The standalone app loaded https://www.rfc-editor.org/rfc/rfc2606.html; its native tree showed “Reserved Top Level DNS Names”, the committed HTTPS origin, and enabled Share. No synthetic frame event or video edit. [Media SHA-256](SHA256SUMS).

| Exact-head run | Result |
|---|---|
| Bun 1.4.2: `bun test src tools/test-server` | 243 passed, 0 failed; 23 files, 1,030 assertions |
| `bun exact.mjs contract build app.contract --json` | Exit 0, no errors; two warnings (`lower-key-position`, `tamber-unreachable`) |
| `bun exact.mjs test ios` on four contract files | Read 12/12; browser-trails 3/3; open-site 4/4; open-site-activity 1/1 |
| `bun exact.mjs ios` | Built and installed the standalone app on Ion Seed Exact |
| `python3 tools/test-browser-frame.py`, twice | 2/2: local HTTP 302 → 200 across distinct ports (49156 → 65253; 49775 → 49462). Each showed the final authority marked Not secure, enabled Share and returned to Hypermedia. |

Scope: simulator and affected suites only. The external HTTPS journey is separate from the local HTTP redirect checks. No new baseline, full iOS suite, physical device or TestFlight run.
