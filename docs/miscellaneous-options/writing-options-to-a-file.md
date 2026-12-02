---
title: Writing options to a file
weight: 25
---

Large option payloads can exceed operating-system command-line limits. Write options to a temporary file instead:

```go
page := browsershot.URL("https://example.com").WriteOptionsToFile()
```

The file is private to the current user and removed after execution, including on errors. `SetCustomTempPath` changes the directory used for temporary HTML, runner and option files.
