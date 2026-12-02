---
title: Creating HTML
weight: 3
---

Browsershot can get the HTML of a page after JavaScript has executed:

```go
html, err := browsershot.URL("https://example.com").BodyHTML(ctx)
```

`BodyHTML` returns the full document HTML, matching Puppeteer's `page.content()`.

### Evaluate

Browsershot can evaluate JavaScript on the page:

```go
var ratio float64
err := browsershot.URL("https://example.com").DeviceScaleFactor(2).
    Evaluate(ctx, "window.devicePixelRatio", &ratio)
```

The result is decoded with `encoding/json` into the supplied pointer. Use structs, slices, maps or `json.RawMessage` for compound values. Expressions that return `undefined` do not have a JSON representation and return a decoding error.
