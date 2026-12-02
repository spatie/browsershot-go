---
title: Disabling redirects
weight: 26
---

To prevent Chrome from following HTTP redirects:

```go
page := browsershot.URL("https://www.spatie.be").DisableRedirects()
```

Aborting a redirect can cause navigation to return an error. This does not block every JavaScript-initiated navigation and is not a substitute for network isolation.
