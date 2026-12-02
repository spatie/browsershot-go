---
title: Changing the value of a dropdown
weight: 4
---

You can change the value of a dropdown with `SelectOption`. Combine it with typing and clicking to capture a page after submitting a form:

```go
err := browsershot.URL("https://example.com").
    Type("#firstName", "My name").SelectOption("#state", "MT").Click("#submit").
    Delay(time.Second).Save(ctx, "form.png")
```

As in PHP, all typing runs first, then selects, then clicks, then locator clicks. Call order across those groups does not change that sequence.
