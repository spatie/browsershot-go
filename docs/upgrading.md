---
title: Upgrading
weight: 4
---

## v0.1.1 render hardening

The Go API is unchanged. These defaults and custom-runner details changed to match PHP 5.6.0:

- Downloads are denied for local and remote Chrome. Set `downloadBehavior` with `SetOption` to allow them explicitly.
- Navigation headers and credentials stay within the rendered origin. HTTP to HTTPS upgrades on the same hostname with default ports remain allowed. Supplied HTML needs `SetContentURL` to define that origin.
- POST fields apply to the first main-frame request. Same-origin 307 and 308 redirects can repeat them, but cross-origin repeats are blocked.
- `DisableRedirects` also blocks main-frame navigations initiated by the page before configured interactions start. `BlockDomains` normalizes case and trailing dots. Its WebSocket blocking requires Node 24 and Puppeteer 24.42 or higher and works only with local Chrome.
- Supplied HTML cannot open new windows, even when local asset access is allowed. In new headless mode and remote Chrome, HTML passed to `HTML` should remain below about 70 MB because it is served through request interception.
- Remote renders no longer reuse browser cookies, storage or logins. Supply cookies with `UseCookies`.
- Each diagnostic list is limited to 10,000 entries and 2 MiB. Strings are truncated at 10,000 UTF-16 code units, or 100,000 for console messages, without splitting a surrogate pair.
- Options now travel through stdin. A script supplied with `SetBinPath` must read JSON from stdin when its argument is `-`, or use `WriteOptionsToFile` for the unchanged file format. `WithRunner` and the exported `Command` and `Result` types are unchanged.
- The minimum Puppeteer version is now 23.9.

## Local file access in supplied HTML

Local file requests from supplied HTML are blocked during rendering. For trusted HTML that requires local assets, add `AllowLocalFileAccess()`. `HTMLFromFilePath` intentionally retains local-resource access. See [local file access](/docs/browsershot-go/v1/usage/introduction#local-file-access).

## From PHP or Rust to Go

- Go methods use exported names such as `URL`, `HTML`, `PDF` and `HeaderHTML`. Operations accept `context.Context` first and return errors instead of throwing exceptions.
- `Timeout`, `ProtocolTimeout`, `Delay`, typing delays and click delays use `time.Duration`. Raw `SetOption` values retain Puppeteer's millisecond units.
- Validation occurs when rendering. `URL` accepts only HTTP and HTTPS. Use `HTMLFromFilePath` for local HTML.
- `Evaluate(ctx, expression, &target)` decodes arbitrary JSON values rather than returning a string for every result.
- Builders are mutable. Use a separate instance per concurrent operation. Each output call opens a fresh browser page. Diagnostic accessors reuse the last output until the next render.
- `TransformImage` replaces PHP's dynamic image-method forwarding and Rust's image callback. It works with encoded bytes and accepts a context. There is no mandatory image library.
- `WithRunner` replaces browser execution. `SetBinPath` replaces only the embedded Node script. Node and Puppeteer are still required by the default runner, unlike the native-CDP Rust port.
- `Device` replaces the default viewport automatically. `WindowSize` called afterward can override it.
- POST fields are encoded correctly, including Unicode and reserved characters, as learned from the Rust port. POST applies only to the initial main navigation and same-origin 307 and 308 repeats, not assets or later navigations. Navigation-specific headers apply to POST too.
- Locator click errors are returned rather than logged and ignored. Custom browser environment values override inherited values.
- Temporary files use Go's `os.MkdirTemp` and are removed after every operation. No temporary-directory implementation is copied and no dependency on another Go port is required.
- Legacy aliases such as `SetDelay`, `SetUserDataDir` and `Base64pdf` are replaced by `Delay`, `UserDataDir` and `Base64PDF`. Command assembly methods are replaced by the exported `Command` protocol and `WithRunner`.

## Release policy

The first release is v0.1.0. Later versions advance only the patch number, including breaking changes. The documentation alias remains v1.
