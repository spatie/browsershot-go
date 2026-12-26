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

Each render creates a fresh browser context and closes it afterwards, including after a render error. It does not reuse cookies, storage or logins from the remote browser or previous renders. Pass cookies explicitly with `UseCookies`. Browsershot disconnects without closing the shared browser.

Downloads are denied in the new context by default, even if the remote browser allows them. See [download behavior](/docs/browsershot-go/v1/miscellaneous-options/setting-an-arbirary-option#downloads).
