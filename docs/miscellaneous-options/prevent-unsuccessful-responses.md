---
title: Prevent unsuccessful responses
weight: 13
---

To return an error when the main page responds with a 4xx or 5xx status:

```go
page := browsershot.URL("https://example.com").PreventUnsuccessfulResponse()
html, err := page.BodyHTML(ctx)
```

Check `errors.Is(err, browsershot.ErrUnsuccessfulResponse)`. The `FailedRequests` field in `page.Output()` retains the HTTP status and URL, including on failure. Pass `false` to restore the default behavior.
