---
title: Getting console output
weight: 9
---

To get Chrome's console output, call `ConsoleMessages`:

```go
func consoleMessages(ctx context.Context) error {
    messages, err := browsershot.URL("https://example.com").ConsoleMessages(ctx)
    if err != nil {
        return err
    }
    fmt.Println(messages)
    return nil
}
```

Each console message contains its `Type`, `Message`, `Location` and `StackTrace`.

Each diagnostic list, including console messages, page errors, requests, failed requests and redirect history, stops collecting at 10,000 entries or 2 MiB of serialized entries. Strings are truncated at 10,000 UTF-16 code units, or 100,000 in console messages, without splitting a surrogate pair. These limits do not truncate the rendered result.
