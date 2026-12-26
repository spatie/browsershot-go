---
title: Setting an arbitrary option
weight: 15
---

You can set arbitrary Puppeteer options using `SetOption`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").SetOption("landscape", true).
        SetOption("viewport.width", 1200).Save(ctx, "example.png")
}
```

Values must be JSON serializable. Use dot notation for nested options.

## Downloads

Downloads are denied by default in both local and remote Chrome. To allow them for a trusted page, set Puppeteer's download behavior and an absolute download directory:

```go
page := browsershot.URL("https://example.com").
    SetOption("downloadBehavior", map[string]string{
        "policy": "allow",
        "downloadPath": "/absolute/path/to/downloads",
    })
```
