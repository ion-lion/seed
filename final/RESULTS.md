# Final tested local commit

See tested-sha.txt, source.sha256, fixed.sha256 and installed-verified.txt. Same permanent driver against the original verified bundle failed both cases (../red.log). This final rebuild also avoids publishing old native history availability when adjacency becomes uncertain. Enuc job `r13-live-final` ran sequentially on the exclusive Clipper simulator, exit 0 (final.rc):

```
cd ~/Code/read13-tab-history/frontend/apps/mobile-exact
source ~/.zshenv; export EXACT2=~/Code/exact AGENT_DEVICE_HEADLESS=1 PYTHONDONTWRITEBYTECODE=1
# Bun commands use direnv exec ~/.config/seed-exact
bun run test
bun exact.mjs contract build app.contract --json
bun tools/test-tab-history.ts --sim "$EXACT_SIM"
bun exact.mjs ios --sim "$EXACT_SIM"
# Set TRAIL_EVIDENCE separately to a fresh directory for each run. Exclusive empty fixture baseline required.
python3 -u tools/test-live-frame-device.py
python3 -u tools/test-trail-device.py
python3 -u ~/read13-evidence/live-frame-fix/delayed.py
```
295/295 Bun, 1951 assertions. Both iOS Contract cases passed. Compiler: no errors; position-key and theme diagnostics, no frame diagnostics. Native push/back/forward: 0 additional GETs, DOM draft intact, saved cursor 1/0/1. One later-link recovery GET after Retry, authority and exact saved URL asserted. Two-tab terminate/relaunch/switch/Forward passed. Held response released after tab change: new tab unaffected, saved bytes identical. No inference about whether WK delivered a callback internally. See green/, tabs/relaunch.mp4, late/delayed/, their sibling logs and cleanup.txt. No forms or WK history restored after a remount. No push, PR, or queue edit.
