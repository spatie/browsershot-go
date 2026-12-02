---
title: Performance
weight: 13
---

By default Browsershot captures requested URLs. Pages with many data URLs can consume additional memory. Disable capture with:

```go
page := browsershot.HTML("More data URLs exist in this document").DisableCaptureURLs()
```

`TriggeredRequests` then returns an empty collection. Other diagnostics remain enabled. `UserDataDir` can reuse browser caches, and remote Chrome can avoid launching a new browser for each output operation.
