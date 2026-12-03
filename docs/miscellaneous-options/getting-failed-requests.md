---
title: Getting failed requests
weight: 10
---

To get unsuccessful HTTP responses encountered while loading a page:

```go
func failedRequests(ctx context.Context) error {
    requests, err := browsershot.URL("https://example.com").FailedRequests(ctx)
    if err != nil {
        return err
    }
    fmt.Println(requests)
    return nil
}
```

Each result has a `Status` and `URL`. For example, a missing image will have status 404 and the URL of that image.
