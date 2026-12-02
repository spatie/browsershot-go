---
title: Sending POST requests
weight: 14
---

Requests use GET by default. Make the initial page request a POST with:

```go
page := browsershot.URL("https://example.com").Post(map[string]string{"foo": "bar", "search": "café & tea"})
```

The content type is `application/x-www-form-urlencoded`. Pass unencoded fields. Browsershot encodes names and values, including reserved characters and Unicode. Resources remain GET requests and redirects follow Chrome's normal behavior. Navigation-specific headers are retained.
