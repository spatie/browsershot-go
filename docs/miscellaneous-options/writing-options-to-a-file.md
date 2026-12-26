---
title: Writing options to a file
weight: 25
---

Options are sent through stdin by default, so their contents do not appear in process arguments and are not limited by command-line length. You can write them to a temporary file instead:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").WriteOptionsToFile().Save(ctx, "example.png")
}
```

The temporary file is readable only by the current user on Unix, inside a private temporary directory. It is removed after execution. Custom scripts configured with `SetBinPath` must support stdin or this file argument format.
