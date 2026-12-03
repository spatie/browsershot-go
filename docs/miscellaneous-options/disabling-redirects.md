---
title: Disabling redirects
weight: 26
---

To prevent Chrome from following HTTP redirects:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://www.spatie.be").DisableRedirects().Save(ctx, "example.png")
}
```

Aborting a redirect can cause navigation to return an error.
