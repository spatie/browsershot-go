---
title: Setting the timeout
weight: 17
---

The default operation timeout is 60 seconds. Change it with a Go duration:

```go
err := browsershot.URL("https://example.com").Timeout(120*time.Second).Save(ctx, "example.png")
```

`ProtocolTimeout(30*time.Second)` changes Puppeteer's DevTools protocol timeout. `ctx` may impose an earlier deadline or cancellation. Cancellation returns `context.Canceled` or `context.DeadlineExceeded` and asks the runner to close Chrome before forcefully terminating it. Custom runners must honor their context.
