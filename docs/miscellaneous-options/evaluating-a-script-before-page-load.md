---
title: Evaluating a script before page load
weight: 27
---

Sometimes JavaScript must run before the page's own scripts. `EvaluateOnNewDocument` injects a script before each page load:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        EvaluateOnNewDocument("window.myFlag = true").Save(ctx, "example.png")
}
```

Pass a statement, not a function expression. This is useful for stubbing globals, injecting polyfills or disabling analytics before navigation.
