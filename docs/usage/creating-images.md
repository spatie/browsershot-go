---
title: Creating images
weight: 2
---

Here's the easiest way to create an image of a webpage:

```go
err := browsershot.URL("https://example.com").Save(ctx, "example.png")
```

## Formatting the image

By default screenshots are PNG. Use JPEG with an optional quality, or WebP. The filename does not select the image format.

```go
err := browsershot.URL("https://example.com").SetScreenshotType("jpeg", 90).Save(ctx, "example.jpg")
```

## Sizing the image

The default viewport is 800 × 600.

```go
page := browsershot.URL("https://example.com").WindowSize(640, 480)
```

Capture a portion with `Clip(x, y, width, height)`, or an element with `Select(".some-selector", 3)`. Index 3 selects the fourth match. The default index is zero.

### Getting a screenshot as base64

```go
data, err := browsershot.URL("https://example.com").Base64Screenshot(ctx)
```

## Manipulating the image

Use `TransformImage` for application-defined processing. It receives encoded bytes and must return encoded bytes. It applies to `Screenshot`, `Base64Screenshot` and saved screenshots, not PDFs. Multiple transforms run in registration order and stop on the first error.

```go
page := browsershot.URL("https://example.com").TransformImage(
    func(ctx context.Context, data []byte) ([]byte, error) {
        return myImageProcessor(ctx, data)
    },
)
```

No Go image-port dependency is required, and no internals are copied. Plug in your chosen released image library. PHP's dynamic image-method forwarding is replaced by this hook.

## Taking a full page screenshot

```go
page := browsershot.URL("https://example.com").FullPage()
```

## Setting the device scale

`DeviceScaleFactor(2)` or `DeviceScaleFactor(3)` captures at higher pixel density. Values are clamped to 1 through 3.

## Mobile emulation

Use `Mobile()` and `Touch()` with a mobile user agent. Pass `false` to disable either option.

```go
page := browsershot.URL("https://example.com").UserAgent("My Mobile Browser 1.0").Mobile().Touch()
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
page := browsershot.URL("https://example.com").WaitForSelector("#ready", map[string]any{"visible": true})
```

## Adding JS

`AddScriptTag(map[string]string{"content": "window.ready = true"})` adds JavaScript before capture. Puppeteer's `url` and `path` options also work.

## Adding CSS

`AddStyleTag(map[string]string{"content": "body { font-size: 14px }"})` adds CSS before capture.

## Output directly to the browser

`Screenshot(ctx)` returns bytes. Write them to your HTTP response with the corresponding image content type.

## Setting the user data directory

`UserDataDir("/absolute/path/to/session")` stores browser session data. Reusing it can improve performance but may introduce cache problems. Do not open the same directory from simultaneous Chrome processes.
