---
title: Getting console output
weight: 9
---

To get Chrome's console output, call `ConsoleMessages`:

```go
messages, err := browsershot.URL("https://example.com").ConsoleMessages(ctx)
```

Each `ConsoleMessage` contains `Type`, `Message`, `Location` and `StackTrace`. Location and stack trace retain Puppeteer's JSON. These accessors reuse the last render, so calling them after `Screenshot` or `PDF` does not open another page.

`PageErrors(ctx)` returns uncaught JavaScript exceptions with `Name` and `Message`. `Output()` returns all diagnostics, including those collected during a failed render.
