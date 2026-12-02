---
title: Using HTTP authentication
weight: 23
---

Provide credentials for HTTP authentication:

```go
page := browsershot.URL("https://example.com").Authenticate("username", "password")
```
