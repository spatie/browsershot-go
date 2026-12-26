---
title: Disabling redirects
weight: 26
---

To prevent Chrome from following HTTP redirects, script redirects and meta refreshes during page loading:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://www.spatie.be").DisableRedirects().Save(ctx, "example.png")
}
```

Aborting a redirect can cause navigation to return an error.

Later main-frame navigations are blocked until your configured interactions start. Explicit clicks and injected scripts can still navigate the page. HTTP redirects remain blocked during those interactions.

## Blocking domains

`BlockDomains` compares hostnames without regard to case or a trailing dot. It blocks matching navigation and resource requests. With Node 24 and Puppeteer 24.42 or higher it also blocks WebSockets in locally launched Chrome. Remote Chrome does not support that launch-time WebSocket blocklist.

Locally launched Chrome keeps its popup blocker enabled and blocks new web contents in headless shell. Supplied HTML also receives a sandbox policy that prevents new windows, including windows opened by configured clicks.
