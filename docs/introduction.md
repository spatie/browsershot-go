---
title: Introduction
weight: 1
---

The package can convert a webpage to an image or PDF. The conversion is done behind the scenes by [Puppeteer](https://github.com/puppeteer/puppeteer), which controls a headless version of Google Chrome.

Here's a quick example:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Save(ctx, "example.png")
}
```

It will save a PDF if the path passed to `Save` has a `pdf` extension.

```go
func savePDF(ctx context.Context) error {
    return browsershot.URL("https://example.com").Save(ctx, "example.pdf")
}
```

You can also use arbitrary HTML input. Replace `URL` with `HTML`:

```go
func saveHTML(ctx context.Context) error {
    return browsershot.HTML("<h1>Hello world!</h1>").Save(ctx, "example.pdf")
}
```

Browsershot can get the HTML after JavaScript has executed:

```go
func pageHTML(ctx context.Context) (string, error) {
    return browsershot.URL("https://example.com").BodyHTML(ctx)
}
```

To retrieve the requests the page triggered:

```go
func pageRequests(ctx context.Context) ([]browsershot.Request, error) {
    return browsershot.URL("https://example.com").TriggeredRequests(ctx)
}
```

Import `context` and `github.com/spatie/browsershot-go`. The save examples return errors from a function. For methods that return data and an error, check the error before using the data. See [installation and setup](/docs/browsershot-go/v1/installation-setup), then [usage](/docs/browsershot-go/v1/usage/introduction).
