---
title: Ignore HTTPS errors
weight: 11
---

You can ignore HTTPS certificate errors if necessary:

```go
page := browsershot.URL("https://example.com").IgnoreHTTPSErrors()
```

This disables certificate verification for the browser session. Prefer fixing the certificate in production.
