---
title: Installation & setup
weight: 4
---

This package can be installed through Go modules.

```sh
go get github.com/spatie/browsershot-go@v0.1.0
npm install puppeteer
```

This package requires Puppeteer and Chrome to be installed. You can find installation instructions on the [requirements page](/docs/browsershot-go/v1/requirements).

Import the Go package with:

```go
import "github.com/spatie/browsershot-go"
```

### Using Browsershot on AWS Lambda

Use a Lambda-compatible Chrome binary and set `SetChromePath`. The PHP sidecar package is not a Go integration. You can replace process execution with `WithRunner` if your application renders through another service.
