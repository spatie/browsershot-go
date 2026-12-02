---
title: Passing environment variables to the browser
weight: 12
---

Use `SetEnvironmentOptions` for variables that affect the Chrome process:

```go
page := browsershot.URL("https://example.com").SetEnvironmentOptions(map[string]string{"TZ": "Pacific/Auckland"})
```

Explicit values override inherited environment variables. `SetNodeEnv` configures the Node runner instead. Never put credentials in public debug output.
