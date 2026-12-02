---
title: Adding extra headers to the navigational request
weight: 2
---

To add custom HTTP headers only to navigational requests, use `SetExtraNavigationHTTPHeaders`:

```go
page := browsershot.URL("https://example.com").
    SetExtraNavigationHTTPHeaders(map[string]string{"X-Custom-Header": "value"})
```

These headers are not added to external resources that make up the page. They also apply to the initial POST navigation.
