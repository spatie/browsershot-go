---
title: Introduction
weight: 1
---

In all examples it is assumed that you imported `context` and `github.com/spatie/browsershot-go`, and have a context named `ctx`. Every output operation returns an error. Check it before using the result.

Browsershot can read the HTML of a URL and convert it to a PDF:

```go
err := browsershot.URL("https://example.com").Save(ctx, "example.pdf")
```

Alternatively, use arbitrary HTML input:

```go
err := browsershot.HTML("<h1>Hello world!</h1>").Save(ctx, "example.pdf")
```

Browsershot can produce [images](/docs/browsershot-go/v1/usage/creating-images), [PDFs](/docs/browsershot-go/v1/usage/creating-pdfs), and [HTML](/docs/browsershot-go/v1/usage/creating-html).

Each output operation opens a fresh page. Options and interactions are reapplied. Diagnostic accessors reuse the last output, or render a page if there has not been an output yet. Builders are mutable and must not be shared between goroutines.

## Local file access

HTML passed to `HTML` or `SetHTML` cannot load local files by default. Browsershot blocks `file:` requests in Chrome, including images, stylesheets, scripts and iframes. This includes absolute filesystem paths and file URLs constructed by JavaScript.

Blocked resources will not appear in the output. File URLs are blocked during rendering rather than rejected by `HTML`.

For trusted HTML that intentionally loads local assets, explicitly allow access:

```go
err := browsershot.HTML(`<img src="file:///var/www/app/public/logo.png">`).
    AllowLocalFileAccess().SavePDF(ctx, "example.pdf")
```

This applies to PDFs, screenshots and HTML evaluation. Restore the restriction with `AllowLocalFileAccess(false)`. Only enable this for HTML you trust. It permits access to any local file readable by Chrome, not just your public directory. It does not disable HTML validation checks or Chrome's own security restrictions.

`HTMLFromFilePath` and `SetHTMLFromFilePath` intentionally render local HTML files and retain local-resource access. `SetContentURL` controls how relative paths resolve. HTTP resources are not blocked by the local-file restriction.

Browsershot is not a sandbox for untrusted HTML. You remain responsible for validating HTML and URLs. Isolate the browser's filesystem and network access when rendering untrusted content. Blocking local files does not prevent requests to internal HTTP services. `URL` accepts only HTTP and HTTPS. Explicit local HTML loading uses `HTMLFromFilePath`.
