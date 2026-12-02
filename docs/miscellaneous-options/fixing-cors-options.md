---
title: Fixing CORS issues
weight: 8
---

If you experience CORS issues, Chromium's `--disable-web-security` flag disables those checks:

```go
page := browsershot.URL("https://example.com").AddChromiumArguments("disable-web-security")
```

Use this only for trusted content in an isolated browser. It weakens browser security.
