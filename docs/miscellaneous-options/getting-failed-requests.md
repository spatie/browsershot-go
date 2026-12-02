---
title: Getting failed requests
weight: 10
---

To get unsuccessful HTTP responses encountered while loading a page:

```go
requests, err := browsershot.URL("https://example.com").FailedRequests(ctx)
```

Each result has `Status` and `URL`. A missing image may have status 404 and its image URL. Like PHP, this collection records HTTP responses outside 200 through 399, not every aborted request or transport failure.
