---
title: Setting an arbitrary option
weight: 15
---

Set arbitrary Puppeteer options with `SetOption`:

```go
page := browsershot.URL("https://example.com").SetOption("landscape", true).
    SetOption("viewport.width", 1200)
```

Values must be JSON serializable. Dotted keys address nested objects. Options are passed to Puppeteer, so unsupported fields have Puppeteer's behavior. Unlike Rust, the Go port does not maintain an allowlist. Browser-runner-specific options follow the names in `bin/browser.cjs`.
