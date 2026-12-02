---
title: Upgrading
weight: 4
---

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
- POST fields are encoded correctly, including Unicode and reserved characters, as learned from the Rust port. POST applies only to the initial main navigation, not assets or redirected requests. Navigation-specific headers apply to POST too.
- Locator click errors are returned rather than logged and ignored. Custom browser environment values override inherited values.
- Temporary files use Go's `os.MkdirTemp` and are removed after every operation. No temporary-directory implementation is copied and no dependency on another Go port is required.
- Legacy aliases such as `SetDelay`, `SetUserDataDir` and `Base64pdf` are replaced by `Delay`, `UserDataDir` and `Base64PDF`. Command assembly methods are replaced by the exported `Command` protocol and `WithRunner`.

## Release policy

The first release is v0.1.0. Later versions advance only the patch number, including breaking changes. The documentation alias remains v1.
