---
title: Writing options to a file
weight: 25
---

If your options are too large for the command line, you can write them to a temporary file instead:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").WriteOptionsToFile().Save(ctx, "example.png")
}
```

The temporary file is removed after execution.
