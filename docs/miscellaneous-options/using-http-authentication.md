---
title: Using HTTP authentication
weight: 23
---

Provide credentials for HTTP authentication:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Authenticate("username", "password").Save(ctx, "example.png")
}
```
