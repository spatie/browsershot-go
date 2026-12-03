---
title: Creating images
weight: 2
---

Here's the easiest way to create an image of a webpage:

```go
func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").Save(ctx, "example.png")
}
```

## Formatting the image

By default screenshots are PNG. Use JPEG with an optional quality, or WebP. The filename does not select the image format.

```go
func jpeg(ctx context.Context) error {
    return browsershot.URL("https://example.com").SetScreenshotType("jpeg", 90).
        Save(ctx, "example.jpg")
}
```

## Sizing the image

The default viewport is 800 × 600.

```go
func sizedScreenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").WindowSize(640, 480).
        Save(ctx, "example.png")
}
```

Capture a portion with `Clip(x, y, width, height)`, or an element with `Select(".some-selector", 3)`. Index 3 selects the fourth match. The default index is zero.

### Getting a screenshot as base64

```go
func base64Screenshot(ctx context.Context) (string, error) {
    return browsershot.URL("https://example.com").Base64Screenshot(ctx)
}
```

## Manipulating the image

You can manipulate a screenshot using `TransformImage`. Pass a function that receives the image bytes and returns the processed image bytes:

```go
func processedScreenshot(ctx context.Context, process func(context.Context, []byte) ([]byte, error)) error {
    return browsershot.URL("https://example.com").TransformImage(process).
        Save(ctx, "example.png")
}
```

Use your preferred Go image library in this function. This replaces PHP's image-method forwarding.

## Taking a full page screenshot

```go
func fullPage(ctx context.Context) error {
    return browsershot.URL("https://example.com").FullPage().Save(ctx, "example.png")
}
```

## Setting the device scale

`DeviceScaleFactor(2)` or `DeviceScaleFactor(3)` captures at higher pixel density. Values are clamped to 1 through 3.

## Mobile emulation

You can emulate a mobile view with `Mobile` and `Touch`. `Mobile` takes the page's viewport meta tag into account, and `Touch` enables touch emulation. Combine these with `UserAgent` to take a mobile screenshot:

```go
func mobileScreenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").UserAgent("My Mobile Browser 1.0").
        Mobile().Touch().Save(ctx, "example.png")
}
```

## Device emulation

`Device("iPhone X")` uses [Puppeteer's known devices](https://pptr.dev/api/puppeteer.knowndevices). It replaces the default viewport. Call `WindowSize` afterward if you want to override the device dimensions.

## Backgrounds

`HideBackground()` omits the page's default background. `ShowBackground()` restores it. CSS backgrounds remain subject to Chrome's screenshot behavior.

## Dismiss dialogs

`DismissDialogs()` closes alerts, prompts and confirmation dialogs that would otherwise block rendering.

## Disable JavaScript

`DisableJavascript()` prevents scripts from executing. Some sites will not render correctly without JavaScript.

## Disable images

`DisableImages()` blocks image requests and removes `<img>` elements from the page.

## Block URLs

`BlockURLs([]string{"tracker.example/pixel"})` blocks URLs containing any listed substring.

## Block domains

`BlockDomains([]string{"doubleclick.net", "google-analytics.com"})` blocks exact hostnames.

## Waiting for lazy-loaded resources

`WaitUntilNetworkIdle()` waits for 500 ms without network activity. `WaitUntilNetworkIdle(false)` permits two active connections during that interval.

## Delayed screenshots

`Delay(500*time.Millisecond)` delays capture after the page interactions.

## Waiting for a JavaScript function

`WaitForFunction("window.ready === true")` waits until an expression becomes truthy. Use `SetOption("functionPolling", "mutation")` or a millisecond interval to change polling. `SetOption("functionTimeout", 5000)` sets a function-specific timeout in milliseconds.

## Waiting for a selector

```go
func readyScreenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        WaitForSelector("#ready", map[string]any{"visible": true}).Save(ctx, "example.png")
}
```

## Adding JS

`AddScriptTag(map[string]string{"content": "window.ready = true"})` adds JavaScript before capture. Puppeteer's `url` and `path` options also work.

## Adding CSS

`AddStyleTag(map[string]string{"content": "body { font-size: 14px }"})` adds CSS before capture.

## Output directly to the browser

`Screenshot(ctx)` returns bytes. Write them to your HTTP response with the corresponding image content type.

## Setting the user data directory

`UserDataDir("/absolute/path/to/session")` stores browser session data. Reusing it can improve performance but may introduce cache problems. Do not open the same directory from simultaneous Chrome processes.
