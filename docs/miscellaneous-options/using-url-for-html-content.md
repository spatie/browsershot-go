---
title: Using URL for HTML content
weight: 24
---

Use `SetContentURL` to set the page URL when supplying HTML. Relative paths then resolve against that URL:

```go
page := browsershot.HTML(`<img src="/images/logo.png">`).SetContentURL("https://example.com")
```

Browsershot serves your supplied HTML for the main navigation and lets Chrome fetch relative resources normally. This option has no effect when rendering a URL rather than HTML.
