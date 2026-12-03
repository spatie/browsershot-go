---
title: Clicking on the page
weight: 5
---

You can specify clicks on the page:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Click("#selector1").
        Click("#selector2", browsershot.ClickOptions{Button: "right", Count: 5, Delay: 200*time.Millisecond}).
        Save(ctx, "example.png")
}
```

You can also use `LocatorClick` to click an element with Puppeteer's locator API.
