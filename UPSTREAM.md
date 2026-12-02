# Upstream sources

- PHP behavior and browser runner from [spatie/browsershot](https://github.com/spatie/browsershot), commit `20376bb659670ef124a6e92388d616cfcae921d4`, MIT licensed.
- Rust API and behavior reference from [spatie/browsershot-rust](https://github.com/spatie/browsershot-rust), commit `3262e2ebd790052161833a4978009b59dfaf64dc`. The POST-encoding correction informed the Go runner. No Rust implementation or dependency internals were copied.
- Go scaffolding from [spatie/package-skeleton-go](https://github.com/spatie/package-skeleton-go), commit `4bdf3b8005b5e6e03f612e6adbb3c9a63239ce08`.

The embedded `bin/browser.cjs` is derived from the PHP package and retains its MIT license through this repository's LICENSE.md. Go-specific differences are documented in `docs/upgrading.md`.
