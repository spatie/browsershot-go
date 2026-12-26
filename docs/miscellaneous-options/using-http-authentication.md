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

Browsershot answers authentication challenges only for the rendered origin or a proxy. An upgrade from HTTP to HTTPS on the same hostname with default ports is also allowed. Credentials are not sent to another subdomain or port.

When supplying HTML, use `SetContentURL` to define the rendered origin.
