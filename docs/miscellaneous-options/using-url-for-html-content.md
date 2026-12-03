---
title: Using URL for HTML content
weight: 24
---

Use `SetContentURL` to set the page URL when supplying HTML. Relative paths then resolve against that URL:

```go
func screenshot(ctx context.Context) error {
    return browsershot.HTML(`<img src="/images/logo.png">`).
        SetContentURL("https://example.com").Save(ctx, "example.png")
}
```
