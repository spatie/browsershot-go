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

These headers apply only to navigation requests to the rendered origin, including its frames. They are not sent to another origin or added to asset requests. An upgrade from HTTP to HTTPS on the same hostname with default ports also receives them. A different subdomain or port does not.

When supplying HTML, use `SetContentURL` to define the rendered origin. `SetExtraHTTPHeaders` still explicitly adds headers to every request.
