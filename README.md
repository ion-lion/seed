# Integrated New tab and recents: draft delivery evidence

Product head: `8c111e0a5e7395e91cc0b489ceccbd298a23309d`.
Upstream main: `8f098e9849cfa7f151973407467cfec6b6ff9e8b`.
Stack prerequisites: #1540 at `0e92bdfb4ef31cd6a511c5dd387fbf57b8c0172d`; #1542 at `6dca387b8ce1b86063519643fb43cdf72dba7c18`.
Integration parent: `2b57ffc159ae5e3eda89dd1f4430e3a0d4fb5be6`.

## Evidence provenance
These are unmodified `simctl io screenshot` captures of the installed iOS 27.0 simulator app `media.hyper.seed` on the dedicated Ion simulator, not mockups. All four PNGs are 1206 × 2622. The native journey uses two synthetic loopback HTTP origins, not production sites. Their ports are ephemeral and not public starting links. Screenshots show states; they are NOT a continuous recording.

`RESULTS.md` and `provenance.txt` are the original pre-commit validation report: the integration parent plus a working diff was tested. Delivery did not rerun or alter those tests. Before committing, the complete tracked patch and all three new files were matched byte-for-byte to `source.sha256`. The resulting product commit therefore contains those tested bytes; no new tabs files were included. `source.sha256` hashes the tracked patch plus the three formerly untracked files, not a combined post-commit diff. Original absolute paths remain in the provenance files.

- `new-tab-empty.png`: chosen New tab after clearing, NOT proof that an existing install ignored its saved preference. Fresh unsigned default was tested separately by a native Contract with HTTPS failed.
- `seed-and-web-recents.png`: successful Seed URL and final redirected web URL together, query and fragment retained. Native accessibility snapshot and request log agree with the addresses in this capture.
- `validated-recents.png`: state after same-document navigation, failure and abandonment checks.
- `cleared-after-relaunch.png`: empty list after Clear and real standalone relaunch.

## Prior baseline, explicitly not a matched recording
The PR embeds the already-published [main Open-site form](https://raw.githubusercontent.com/ion-lion/seed/89a50a55304b60845be8764ceff9e00146e5d721/baseline-open-site-form.png), captured for #1540 at main `8f098e9849cfa7f151973407467cfec6b6ff9e8b`. This delivery fetched it publicly and matched its SHA-256 to the original Clipper file: `a07b01b9181b2936ce9bfe756639b0fd7631287a1cc2d6b69551cc1f1a20c998`. The original baseline compiler/drive log shows Open site from the Hypermedia home. No baseline build, code or simulator configuration was changed for delivery.

This is historical main address entry beside the new recent-list screen: different routes, content and capture times. It is NOT a matched before/after relaunch or red/green recents test. The prerequisites already add web entry and optional pinned Start page. The unique recents increment is the comparison from the integration parent, not the entire diff from upstream main.

## Verified outcomes and limits
- Existing logs: 270 Bun passes, 0 failures, 1,357 assertions, 25 files; 7 synthetic iPhone Contract cases; 6 installed-app native checkpoints. Compiler/native build pass; all 13 root test files syntax-compile, not all executed.
- Review: all 18 unique changed files inspected; source hashes match; diff whitespace check passes. Existing public BIP39 test-vector identity in a prerequisite fixture is unchanged; no new fixture credential/key/token material was added. Invalid URL user/password strings in new unit tests are deliberate dummy rejection inputs.
- The first commit attempt failed for missing local Git author configuration; retried with the established Ion identity as command-local configuration. No code changed.
- Final native log contains an AX fallback warning and expected BrokenPipeError when the abandoned loopback request was released after closing; six assertions passed. Earlier failed interim harness runs are disclosed in RESULTS.md.
- Existing saved site-home choice remains honored. The new default affects only installations with no stored choice.
- URLs including queries/fragments are retained locally and can contain sensitive browsing data; visible Clear removes the recents list. No new network requests are introduced to record a visit. Storage operations scan/write at most 32 rows; URL length is not capped here, so payload cost still scales with URL/title size. No latency benchmark claimed.
- No current-head hosted-suite execution, whole-repository format/typecheck, VoiceOver activation, Dynamic Type, keyboard, physical-device, iPad, Android, web-renderer, release-signing, merge or TestFlight result is established by this evidence. Formatting used existing Prettier settings without the absent Tailwind plugin.
- Independent persistent tabs, mixed Seed/web trails and scroll/position restoration are NOT implemented. This remains a partial draft; no review request or merge queue action.

Evidence lives only on a separate orphan assets branch, not in the product PR. Summary files are curated log excerpts; source logs remain on Clipper and in Ion memory.
