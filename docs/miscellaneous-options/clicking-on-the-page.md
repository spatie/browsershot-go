---
title: Clicking on the page
weight: 5
---

You can specify clicks on the page:

```go
page := browsershot.URL("https://example.com").Click("#selector1").
    Click("#selector2", browsershot.ClickOptions{Button: "right", Count: 5, Delay: 200*time.Millisecond})
```

`LocatorClick` uses Puppeteer's locator API. Locator failures return an error rather than silently continuing. Interactions run before waits and capture.
