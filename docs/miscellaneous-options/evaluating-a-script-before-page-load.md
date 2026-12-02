---
title: Evaluating a script before page load
weight: 27
---

Sometimes JavaScript must run before the page's own scripts. `EvaluateOnNewDocument` injects a script before each page load:

```go
page := browsershot.URL("https://example.com").EvaluateOnNewDocument("window.myFlag = true")
```

Pass a statement, not a function expression. This is useful for stubbing globals, injecting polyfills or disabling analytics before navigation.
