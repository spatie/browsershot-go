---
title: Setting the timeout
weight: 17
---

The default timeout of Browsershot is set to 60 seconds. You can modify this timeout using a Go duration:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Timeout(120*time.Second).Save(ctx, "example.png")
}
```

The context can also cancel the operation or set an earlier deadline.
