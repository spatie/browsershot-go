---
title: Changing the language of the browser
weight: 3
---

Use `SetEnvironmentOptions` to change the browser's language:

```go
page := browsershot.URL("https://example.com").SetEnvironmentOptions(map[string]string{"LANG": "en_GB.UTF-8"})
```

For sites that choose language from request headers, set `Accept-Language` through `SetExtraHTTPHeaders` too.
