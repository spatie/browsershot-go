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
