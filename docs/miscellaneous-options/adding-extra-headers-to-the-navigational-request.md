---
title: Adding extra headers to the navigational request
weight: 2
---

You can add extra HTTP headers to the navigational request using `SetExtraNavigationHTTPHeaders`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        SetExtraNavigationHTTPHeaders(map[string]string{"X-Custom-Header": "value"}).
        Save(ctx, "example.png")
}
```

These headers will not be added to the requests for external resources that make up the page.
