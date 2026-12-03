---
title: Adding extra headers to every request
weight: 1
---

You can add extra HTTP headers to every request using `SetExtraHTTPHeaders`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        SetExtraHTTPHeaders(map[string]string{"X-Custom-Header": "value"}).
        Save(ctx, "example.png")
}
```
