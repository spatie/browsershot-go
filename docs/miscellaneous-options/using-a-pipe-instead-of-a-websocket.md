---
title: Using a pipe instead of a WebSocket
weight: 21
---

To connect to a locally launched browser over a pipe instead of a WebSocket:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").UsePipe().Save(ctx, "example.png")
}
```
