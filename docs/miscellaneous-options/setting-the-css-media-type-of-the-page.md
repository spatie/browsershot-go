---
title: Setting the CSS media type of the page
weight: 16
---

PDFs use the print version of a page by default. To emulate screen media:

```go
page := browsershot.URL("https://example.com").EmulateMedia("screen")
```

Use `"print"` for print media or an empty string to clear emulation. You can also emulate media features:

```go
page := browsershot.URL("https://example.com").EmulateMediaFeatures([]map[string]string{
    {"name": "prefers-color-scheme", "value": "dark"},
    {"name": "prefers-reduced-motion", "value": "reduce"},
})
```
