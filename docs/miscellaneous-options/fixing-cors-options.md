---
title: Fixing CORS issues
weight: 8
---

If you experience CORS issues, Chromium's `--disable-web-security` flag disables those checks:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        AddChromiumArguments("disable-web-security").Save(ctx, "example.png")
}
```

Use this only for trusted content in an isolated browser. It weakens browser security.
