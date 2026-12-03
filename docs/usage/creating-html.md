---
title: Creating HTML
weight: 3
---

Browsershot can get the HTML of a page after JavaScript has executed:

```go
func pageHTML(ctx context.Context) (string, error) {
    return browsershot.URL("https://example.com").BodyHTML(ctx)
}
```

`BodyHTML` returns the full document HTML, matching Puppeteer's `page.content()`.

### Evaluate

Browsershot can evaluate JavaScript on the page:

```go
func pixelRatio(ctx context.Context) (float64, error) {
    var ratio float64
    err := browsershot.URL("https://example.com").DeviceScaleFactor(2).
        Evaluate(ctx, "window.devicePixelRatio", &ratio)
    return ratio, err
}
```

The result is decoded into the supplied Go value.
