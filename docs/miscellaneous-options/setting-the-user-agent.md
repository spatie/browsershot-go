---
title: Setting the user agent
weight: 18
---

Set the user agent Chrome should use when taking a screenshot:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        UserAgent("My Special Snowflake Browser 1.0").Save(ctx, "example.png")
}
```
