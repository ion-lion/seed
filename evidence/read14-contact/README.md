# Archived contact vs. current contact

Tested Seed commit `72a95db1c794eb332d46edc620a1e5c847fcff68`. From a separate checkout of this evidence branch, set `SEED_WORKTREE` to the product checkout at that commit. Install its Go/pnpm dependencies, then `bash run.sh`. Requires Linux, Go, Bun, flock and sha256sum. The script temporarily copies two probe files to the checkout and removes them on exit. No real users, public network writes or simulator are involved.

`wire/fixture.json` is derived from the two signed synthetic inputs, independently of the selected protobuf bytes. Five GETs to the loopback shared `/api/Resource` handler passed: old, edited, unpinned latest, latest with old hint, old again. The generated Connect client receives the recorded binary Go replies. The test checks actual response CID, fields, flags, timestamps and forwarded selectors. It is not a test of a deployed gateway, Remix middleware, or a mobile app.
