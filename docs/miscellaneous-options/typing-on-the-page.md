---
title: Typing on the page
weight: 20
---

You can type on the page to fill form fields:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Type("#firstName", "My name", 20*time.Millisecond).
        Click("#submit").Delay(time.Second).Save(ctx, "example.png")
}
```

The optional delay is the time between keystrokes.
