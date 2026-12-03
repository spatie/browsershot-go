---
title: Changing the language of the browser
weight: 3
---

You can change the language of the browser using `SetEnvironmentOptions`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        SetEnvironmentOptions(map[string]string{"LANG": "en_GB.UTF-8"}).
        Save(ctx, "example.png")
}
```
