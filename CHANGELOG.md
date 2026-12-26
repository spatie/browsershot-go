# Changelog

All notable changes will be documented here.

## v0.1.1 - 2026-12-26

- Port the PHP 5.6.0 render hardening to the embedded Puppeteer runner.
- Deny downloads by default, scope navigation headers and authentication to the rendered site, and stop cross-origin POST repeats.
- Extend redirect and domain blocking, prevent new windows from supplied HTML, and isolate remote renders in fresh browser contexts.
- Bound diagnostic collection and send options through stdin instead of process arguments.
- Keep the public Go API unchanged. Custom `SetBinPath` scripts must accept stdin or use `WriteOptionsToFile`. See `docs/upgrading.md` for behavior changes and runtime requirements.
- Keep the existing shell-free process launch, private temporary files and URL-encoded POST fields.

## v0.1.0 - 2026-12-02

- Initial Go port with Puppeteer-backed screenshots, PDFs, rendered HTML and JavaScript evaluation.
- Page interaction, device and media emulation, local file controls, remote Chrome, pipe connections and typed diagnostics.
- Context cancellation, replaceable browser runners and image transformation functions.
- Correctly encoded POST form fields without changing resource requests to POST.
- PHP documentation hierarchy adapted for Go. See `docs/upgrading.md` for API differences.
