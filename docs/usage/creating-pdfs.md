---
title: Creating PDFs
weight: 2
---

Browsershot saves a PDF if the path passed to `Save` has a `pdf` extension:

```go
func savePDF(ctx context.Context) error {
    return browsershot.URL("https://example.com").Save(ctx, "example.pdf")
}
```

Alternatively, use `SavePDF` explicitly, or pass HTML:

```go
func saveHTML(ctx context.Context) error {
    return browsershot.HTML("<h1>Hello world</h1>").SavePDF(ctx, "example.pdf")
}
```

`PDF(ctx)` returns PDF bytes and `Base64PDF(ctx)` returns their base64 representation.

## A note on security

Only pass URLs and HTML you trust. Local file requests from `HTML` are blocked by default. If trusted HTML needs local assets, explicitly call `AllowLocalFileAccess()`. See [local file access](/docs/browsershot-go/v1/usage/introduction#local-file-access).

## Sizing the PDF

Use `PaperSize(width, height)` with millimeters, or pass a custom unit as the third argument, such as `PaperSize(8.5, 11, "in")`.

## Using a predefined format

```go
func a4PDF(ctx context.Context) error {
    return browsershot.URL("https://example.com").Format("A4").SavePDF(ctx, "example.pdf")
}
```

Chrome supports Letter, Legal, Tabloid, Ledger and A0 through A6. A4 is 210 × 297 mm. Letter is 8.5 × 11 inches.

## Setting margins

`Margins(top, right, bottom, left)` uses millimeters. Pass a fifth unit argument to change units.

## Headers and footers

Chrome's header and footer are hidden by default. Enable them and provide HTML templates:

```go
func report(ctx context.Context) error {
    return browsershot.HTML("<h1>Report</h1>").ShowBrowserHeaderAndFooter().
        HeaderHTML(`<span class="title"></span>`).
        FooterHTML(`<span class="pageNumber"></span> / <span class="totalPages"></span>`).
        Margins(15, 10, 15, 10).SavePDF(ctx, "report.pdf")
}
```

Template classes `date`, `title`, `url`, `pageNumber` and `totalPages` receive printing values from Chrome. Use `HideHeader` or `HideFooter` to hide one template. Reserve enough space with margins.

## Backgrounds

PDFs omit CSS backgrounds by default. `ShowBackground()` includes them. `TransparentBackground()` requests a transparent page background instead of white.

## Tagged (accessible) PDF

Call `TaggedPDF()` to request a tagged PDF.

## Landscape orientation

Call `Landscape()` for landscape, or `Landscape(false)` for portrait.

## Scale

`Scale(0.5)` changes the print scale. Chrome accepts values between 0.1 and 2.

## Only export specific pages

`Pages("1-5, 8, 11-13")` sets the print range.

## Set the initial page number

`InitialPageNumber(8)` inserts blank pages and excludes them from the output so Chrome's page-number template starts at eight.

## Output directly to the browser

```go
func pdfContents(ctx context.Context) ([]byte, error) {
    return browsershot.HTML("<h1>Report</h1>").PDF(ctx)
}
```

Check the error, set the HTTP `Content-Type` to `application/pdf`, then write the bytes. Use `WaitUntilNetworkIdle`, `WaitForFunction`, `WaitForSelector` or `Delay` for pages that need additional rendering time. Output methods take a context so requests and jobs can cancel browser work.
