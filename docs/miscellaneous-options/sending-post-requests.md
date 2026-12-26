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

POST applies only to the initial main-frame request. Assets, frames and later navigations do not receive these fields. Chrome may repeat the POST after a 307 or 308 redirect to the same origin. Browsershot blocks a redirect that would repeat it on another origin. An upgrade from HTTP to HTTPS on the same hostname with default ports is allowed.
