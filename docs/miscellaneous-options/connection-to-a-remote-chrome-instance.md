---
title: Connection to a remote chromium/chrome instance
weight: 6
---

If a Chrome instance is running with `--remote-debugging-port`, connect with:

```go
page := browsershot.URL("https://example.com").SetRemoteInstance("1.2.3.4", 9222)
```

If the instance cannot be reached, Browsershot falls back to launching Chrome locally. Call `ThrowOnRemoteConnectionError()` to prevent fallback. Check `errors.Is(err, browsershot.ErrRemoteConnection)` for connection failures.

Use `SetWSEndpoint("ws://host:9222/devtools/browser/...")` for a WebSocket endpoint. The runner closes its own page and disconnects without closing the remote browser.
