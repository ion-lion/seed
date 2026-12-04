# PR #1540: native web-navigation recovery

Product head: [`0e92bdfb4ef31cd6a511c5dd387fbf57b8c0172d`](https://github.com/seed-hypermedia/seed/commit/0e92bdfb4ef31cd6a511c5dd387fbf57b8c0172d). Clipper, dedicated Ion Seed Exact simulator on iOS 27.0; [checkout and SDK pin](provenance.txt).

**Prior head (red).** With the `c92840d8f1856ae96bf38b8f13c6f85c5188d242` standalone app, a loopback server closed each connection before HTTP response headers. The [failing native assertion and tree](red.log) show the failure message, disabled Reload and Share, and no Retry.

**New head (green).** [Animated GIF](recovery.gif) / [H.264 clip](recovery.mp4): a first request to `http://127.0.0.1:55460/recovery.html?attempt=same-address` fails. Retry is enabled and Share disabled. The server comes online; tapping Retry requests that same path and query. While response headers are held, there is still no committed origin and Share is still disabled. WKWebView then commits, displays “Real frame result” and the HTTP authority marked Not secure, enables Share, and Back returns to Hypermedia. One continuous simulator capture resized for review; no synthetic events or splices. GIF 360×782, 4 fps, 63 frames; MP4 648×1408, 15 fps. [Media digests](SHA256SUMS).

[Recorded run](journey.log) and native accessibility snapshots: [reader](step1.ax), [failed](step2.ax), [Retry in flight](step3.ax), [committed](step4.ax), [reader again](step5.ax). [Independent native run](native.log) passes first failure, a failed link from an already-committed guest page to another port, and cross-port redirect. No physical-device, TestFlight or full iOS-suite claim.
