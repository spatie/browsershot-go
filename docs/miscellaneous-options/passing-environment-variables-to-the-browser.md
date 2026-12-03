---
title: Passing environment variables to the browser
weight: 12
---

You can pass environment variables to the browser using `SetEnvironmentOptions`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        SetEnvironmentOptions(map[string]string{"TZ": "Pacific/Auckland"}).
        Save(ctx, "example.png")
}
```
