---
title: Prevent unsuccessful responses
weight: 13
---

You may want to return an error when the page response is unsuccessful. You can use `PreventUnsuccessfulResponse`:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        PreventUnsuccessfulResponse().Save(ctx, "example.png")
}
```

Use `errors.Is(err, browsershot.ErrUnsuccessfulResponse)` to check for this error.
