# Convert a webpage to an image or PDF using headless Chrome

[![Latest version](https://img.shields.io/github/v/release/spatie/browsershot-go?style=flat-square)](https://github.com/spatie/browsershot-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/browsershot-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/browsershot-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/browsershot-go.svg)](https://pkg.go.dev/github.com/spatie/browsershot-go)

Browsershot converts URLs and HTML to PNG, JPEG, WebP, PDF or rendered HTML. Puppeteer controls headless Chrome behind the scenes. This is the Go port of [spatie/browsershot](https://github.com/spatie/browsershot).

## Support us

[<img src="https://spatie.be/github-ad-image/browsershot-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/browsershot-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27+, Node 22.12+, Puppeteer 23+ and Chrome.

```sh
go get github.com/spatie/browsershot-go@v0.1.0
npm install puppeteer
```

See [requirements](docs/requirements.md) for custom Node, module and Chrome paths. No PHP runtime is needed.

## Usage

```go
import (
    "context"
    "github.com/spatie/browsershot-go"
)

func screenshot(ctx context.Context) error {
    return browsershot.URL("https://example.com").
        WindowSize(1440, 900).
        FullPage().
        Save(ctx, "example.png")
}
```

Use `HTML("<h1>Hello world</h1>").Format("A4").SavePDF(ctx, "example.pdf")` for a PDF. `Screenshot(ctx)` and `PDF(ctx)` return bytes. `Evaluate(ctx, expression, &value)` decodes a JavaScript result into a Go value.

Builders are mutable and not safe for concurrent use. Each output method opens a fresh page. Configure separate instances for concurrent work. Rendering accepts a context and waits use `time.Duration`. `SetOption` exposes Puppeteer options, `WithRunner` replaces browser execution, and `TransformImage` accepts custom image processing without a required image library.

Only render trusted URLs and HTML. Local files are blocked for supplied HTML unless you call `AllowLocalFileAccess()`. This does not make Chrome a sandbox for untrusted input or prevent access to internal HTTP services.

See the [documentation](https://spatie.be/docs/browsershot-go/v1/introduction).

## Testing

```sh
go test -race ./...
BROWSERSHOT_INTEGRATION=1 go test -race -count=1 ./...
```

The integration suite launches Chrome. CI runs it on Linux, macOS and Windows. Run `go vet ./...` and `staticcheck ./...` for static checks. See [testing](docs/testing.md) for tool installation and browser configuration.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/browsershot-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
