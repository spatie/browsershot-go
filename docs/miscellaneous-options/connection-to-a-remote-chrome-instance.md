---
title: Connection to a remote chromium/chrome instance
weight: 6
---

If you have a remote Chrome instance running with `--remote-debugging-port`, you can connect to it using `SetRemoteInstance`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        SetRemoteInstance("1.2.3.4", 9222).Save(ctx, "example.png")
}
```

If the instance cannot be reached, Browsershot falls back to launching Chrome locally. Call `ThrowOnRemoteConnectionError()` to return an error instead.

You can also connect to a WebSocket endpoint using `SetWSEndpoint`.
