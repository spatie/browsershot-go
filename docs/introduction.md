---
title: Introduction
weight: 1
---

The package can convert a webpage to an image or PDF. The conversion is done behind the scenes by [Puppeteer](https://github.com/puppeteer/puppeteer), which controls a headless version of Google Chrome.

Here's a quick example:

```go
err := browsershot.URL("https://example.com").Save(ctx, "example.png")
```

It will save a PDF if the path passed to `Save` has a `pdf` extension.

```go
err := browsershot.URL("https://example.com").Save(ctx, "example.pdf")
```

You can also use arbitrary HTML input. Replace `URL` with `HTML`:

```go
err := browsershot.HTML("<h1>Hello world!</h1>").Save(ctx, "example.pdf")
```

Browsershot can get the HTML after JavaScript has executed:

```go
html, err := browsershot.URL("https://example.com").BodyHTML(ctx)
```

To retrieve the requests the page triggered:

```go
requests, err := browsershot.URL("https://example.com").TriggeredRequests(ctx)
```

Examples assume `ctx := context.Background()` and the import `"github.com/spatie/browsershot-go"`. Check every returned error in your application. See [installation and setup](/docs/browsershot-go/v1/installation-setup), then [usage](/docs/browsershot-go/v1/usage/introduction).
