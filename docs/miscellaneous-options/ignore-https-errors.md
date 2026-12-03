---
title: Ignore HTTPS errors
weight: 11
---

You can ignore HTTPS certificate errors if necessary:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").IgnoreHTTPSErrors().Save(ctx, "example.png")
}
```

This disables certificate verification for the browser session. Prefer fixing the certificate in production.
