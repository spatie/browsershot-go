---
title: Requirements
weight: 3
---

This package requires Go 1.27 or higher, Node 22.12 or higher, the Puppeteer Node library v23.9 or higher, and Chrome. CI exercises Puppeteer 25 with Node 24. Blocking WebSockets with `BlockDomains` requires Node 24 and Puppeteer 24.42 or higher, and does not work with remote Chrome. No PHP runtime is needed. Unlike the Rust port, this port retains the PHP package's Puppeteer backend.

### Installing Puppeteer on macOS

You can install Puppeteer in your project via npm:

```sh
npm install puppeteer
```

Or install it globally:

```sh
npm install puppeteer --location=global
```

### Installing Puppeteer on a Forge provisioned server

On an Ubuntu server, install Node, Puppeteer and Chrome's shared library dependencies. See [Puppeteer's troubleshooting guide](https://pptr.dev/troubleshooting) for the current distribution-specific package list.

```sh
node -v
npm install -g puppeteer
npx puppeteer browsers install chrome
```

Use `NewHeadless()` when using the full Chrome binary instead of Chrome Headless Shell. Only use `NoSandbox()` in an isolated environment that requires it.

### Custom Node and npm binaries

```go
page := browsershot.HTML("Foo").
    SetNodeBinary("/usr/local/bin/node").
    SetNpmBinary("/usr/local/bin/npm")
```

By default, Browsershot looks for `node` and `npm` on PATH. npm is used only to find globally installed modules when no explicit module path is configured.

### Custom include path

`SetIncludePath` changes the executable search path. Environment references such as `$PATH` are expanded without executing a shell.

```go
page := browsershot.HTML("Foo").SetIncludePath("$PATH:/usr/local/bin")
```

### Custom Node environment variables

```go
page := browsershot.HTML("Foo").SetNodeEnv(map[string]string{"NODE_ENV": "production"})
```

### Custom Node module path

By default, Browsershot searches the current working directory's `node_modules`, global npm modules and `NODE_PATH`. To use another directory:

```go
page := browsershot.HTML("Foo").SetNodeModulePath("/path/to/project/node_modules")
```

### Custom binary path

The browser script is embedded in the Go module. `SetBinPath` replaces it with your own script implementing the [Command and Result protocol](https://pkg.go.dev/github.com/spatie/browsershot-go). `WithRunner` replaces execution entirely.

The default runner passes `-` as the script argument and writes the JSON `Command` to stdin. Custom scripts must read stdin when that argument is present. `WriteOptionsToFile` retains the `-f file://...` argument format.

```go
page := browsershot.HTML("Foo").SetBinPath("/path/to/browser.cjs")
```

### Custom Chrome executable path

```go
page := browsershot.HTML("Foo").SetChromePath("/path/to/chrome").NewHeadless()
```

### Pass custom arguments to Chromium

Arguments are prefixed with `--` if needed. Use `name=value` for arguments with values.

```go
page := browsershot.HTML("Foo").AddChromiumArguments(
    "some-argument-without-a-value",
    "font-render-hinting=none",
)
```
