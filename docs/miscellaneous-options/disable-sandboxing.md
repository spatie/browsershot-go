---
title: Disable sandboxing
weight: 7
---

Some Linux virtualization environments require sandboxing to be disabled:

```go
page := browsershot.URL("https://example.com").NoSandbox()
```

Only do this inside an appropriately isolated environment. It disables a Chrome security boundary.
