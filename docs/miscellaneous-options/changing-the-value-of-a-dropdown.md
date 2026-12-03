---
title: Changing the value of a dropdown
weight: 4
---

You can change the value of a dropdown using `SelectOption`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        Type("#firstName", "My name").SelectOption("#state", "MT").Click("#submit").
        Delay(time.Second).Save(ctx, "form.png")
}
```
