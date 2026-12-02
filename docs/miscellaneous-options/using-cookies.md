---
title: Using cookies
weight: 22
---

Add cookies for the target URL:

```go
page := browsershot.URL("https://example.com").UseCookies(map[string]string{"Cookie-Key": "Cookie-Value"})
```

Specify a domain with the optional second argument, such as `UseCookies(cookies, "ui.example.com")`. Repeated calls append cookies. For supplied HTML, give an explicit domain. For advanced cookie attributes use `SetOption("cookies", value)` with Puppeteer's cookie objects.
