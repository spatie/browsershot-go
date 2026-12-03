---
title: Using cookies
weight: 22
---

You can add cookies to the request to the given URL:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        UseCookies(map[string]string{"Cookie-Key": "Cookie-Value"}).Save(ctx, "example.png")
}
```

You can specify the domain to register cookies to with the optional second argument:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        UseCookies(map[string]string{"Cookie-Key": "Cookie-Value"}, "ui.example.com").
        Save(ctx, "example.png")
}
```
