---
title: Using a pipe instead of a WebSocket
weight: 21
---

To connect to a locally launched browser over a pipe instead of a WebSocket:

```go
page := browsershot.URL("https://example.com").UsePipe()
```
