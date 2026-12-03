---
title: Read redirect history
weight: 26
---

A screenshot may differ from your browser because the site redirects based on geolocation or cookies. Keep track of main-frame responses with:

```go
func redirectHistory(ctx context.Context) error {
    redirects, err := browsershot.URL("https://www.spatie.be").RedirectHistory(ctx)
    if err != nil {
        return err
    }
    fmt.Println(redirects)
    return nil
}
```

Each response has `URL`, `Status`, `Reason` and `Headers`. The history includes the final response as well as redirects.
