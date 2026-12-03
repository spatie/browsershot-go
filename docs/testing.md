---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

For additional static checks, install Staticcheck and run it from the module root:

```sh
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
staticcheck ./...
```

The browser integration tests require Node, Puppeteer and Chrome. They run in CI on Linux, macOS and Windows.

```sh
npm install puppeteer
BROWSERSHOT_INTEGRATION=1 go test -race -count=1 -v ./...
```

Set `BROWSERSHOT_CHROME_PATH` to select a Chrome executable and `BROWSERSHOT_NODE_MODULE_PATH` to select a directory containing Puppeteer. These variables configure the test suite, not the public builder. Applications use `SetChromePath` and `SetNodeModulePath`.

Integration tests check actual image dimensions and colors, element clipping, PDF output, interactions, injected scripts, POST encoding, cookies, navigation headers, diagnostics, local-file blocking and opt-in access, content URLs, errors, cancellation and pipe connections. Unit tests exercise replaceable runners, image transforms and error propagation without requiring a browser.
