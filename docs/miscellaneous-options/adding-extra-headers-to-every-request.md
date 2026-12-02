---
title: Adding extra headers to every request
weight: 1
---

To add custom HTTP headers to the navigation and every resource that makes up the page, use `SetExtraHTTPHeaders`:

```go
page := browsershot.URL("https://example.com").
    SetExtraHTTPHeaders(map[string]string{"X-Custom-Header": "value"})
```
