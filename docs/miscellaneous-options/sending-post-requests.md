---
title: Sending POST requests
weight: 14
---

By default, Browsershot will use a GET request to retrieve a page. You can use a POST request instead:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        Post(map[string]string{"foo": "bar"}).Save(ctx, "example.png")
}
```

Pass unencoded fields. Browsershot sends them as `application/x-www-form-urlencoded` data.
