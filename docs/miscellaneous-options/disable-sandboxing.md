---
title: Disable sandboxing
weight: 7
---

Some Linux virtualization environments require sandboxing to be disabled:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").NoSandbox().Save(ctx, "example.png")
}
```

Only do this inside an appropriately isolated environment. It disables a Chrome security boundary.
