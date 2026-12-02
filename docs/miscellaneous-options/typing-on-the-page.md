---
title: Typing on the page
weight: 20
---

You can type on the page to fill form fields:

```go
page := browsershot.URL("https://example.com").Type("#firstName", "My name", 20*time.Millisecond).
    Click("#submit").Delay(time.Second)
```

The optional delay is between keystrokes. All typing runs before selects and clicks. Combine with `WaitForFunction` or `WaitForSelector` to wait for the result of submission.
