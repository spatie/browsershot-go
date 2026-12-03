---
title: Specifying a proxy server
weight: 19
---

Specify a proxy server for Chrome:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").SetProxyServer("1.2.3.4:8080").Save(ctx, "example.png")
}
```

The value is passed to Chromium's `--proxy-server=` option. See [Chromium network settings](https://www.chromium.org/developers/design-documents/network-settings/).
