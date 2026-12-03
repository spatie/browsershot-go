---
title: Setting the CSS media type of the page
weight: 16
---

Using `EmulateMedia` you can change the CSS media type of the page. The default is `screen`. When creating a PDF, `print` is used instead. Set `screen` to use the screen stylesheet in your PDF:

```go
func screenPDF(ctx context.Context) error {
    return browsershot.URL("https://example.com").EmulateMedia("screen").
        SavePDF(ctx, "example.pdf")
}
```

Use `"print"` for print media or an empty string to clear emulation. You can also emulate media features:

```go
func darkScreenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").EmulateMediaFeatures([]map[string]string{
        {"name": "prefers-color-scheme", "value": "dark"},
        {"name": "prefers-reduced-motion", "value": "reduce"},
    }).Save(ctx, "example.png")
}
```
