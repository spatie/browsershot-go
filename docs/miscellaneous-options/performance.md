---
title: Performance
weight: 13
---

By default, Browsershot captures requested addresses. When your HTML document contains many [data URLs](https://developer.mozilla.org/en-US/docs/Web/HTTP/Basics_of_HTTP/Data_URLs), this can consume additional memory.

You can disable this by calling `DisableCaptureURLs`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.HTML("More data URLs exist in this document").
        DisableCaptureURLs().Save(ctx, "example.png")
}
```
