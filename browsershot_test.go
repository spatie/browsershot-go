package browsershot_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spatie/browsershot-go"
)

func ExampleBrowsershot_Evaluate() {
	page := browsershot.HTML("<h1>Hello world</h1>")
	// A replacement runner can delegate execution to another service.
	page.WithRunner(func(ctx context.Context, command browsershot.Command) (browsershot.Result, error) {
		return browsershot.Result{Value: json.RawMessage(`{"title":"Hello world","count":7}`)}, nil
	})
	var result struct {
		Title string
		Count int
	}
	if err := page.Evaluate(context.Background(), `({title: document.title, count: 7})`, &result); err != nil {
		panic(err)
	}
	fmt.Println(result.Title, result.Count)
	// Output: Hello world 7
}

func TestSourceValidation(t *testing.T) {
	for _, page := range []*browsershot.Browsershot{
		browsershot.URL("file:///etc/passwd"), browsershot.URL("javascript:alert(1)"), browsershot.URL("not a URL"),
		browsershot.HTML(`<iframe src="view-source:https://example.com"></iframe>`),
		browsershot.HTML(`<img src="&#47;&#47;localhost/test">`),
		browsershot.HTML(`<img src="\\127.0.0.1\share">`),
	} {
		_, err := page.BodyHTML(context.Background())
		if !errors.Is(err, browsershot.ErrInvalidInput) {
			t.Fatalf("expected invalid input, got %v", err)
		}
	}
	_, err := browsershot.HTMLFromFilePath(filepath.Join(t.TempDir(), "missing.html")).PDF(context.Background())
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file = %v", err)
	}
}

func TestCustomRunnerTransformAndCleanup(t *testing.T) {
	temp := t.TempDir()
	page := browsershot.HTML("<h1>private HTML</h1>").SetCustomTempPath(temp).
		WithRunner(func(ctx context.Context, command browsershot.Command) (browsershot.Result, error) {
			entries, err := os.ReadDir(temp)
			if err != nil || len(entries) != 1 {
				t.Fatalf("temporary HTML unavailable: %v %v", entries, err)
			}
			data, err := os.ReadFile(filepath.Join(temp, entries[0].Name(), "index.html"))
			if err != nil || string(data) != "<h1>private HTML</h1>" {
				t.Fatalf("HTML = %q, %v", data, err)
			}
			value, _ := json.Marshal(base64.StdEncoding.EncodeToString([]byte("original")))
			return browsershot.Result{Value: value, ConsoleMessages: []browsershot.ConsoleMessage{{Message: "saved diagnostic"}}}, nil
		}).TransformImage(func(ctx context.Context, data []byte) ([]byte, error) {
		return append(data, []byte("-transformed")...), nil
	})
	path := filepath.Join(t.TempDir(), "image.png")
	if err := page.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original-transformed" {
		t.Fatalf("saved transform = %q, %v", data, err)
	}
	encoded, err := page.Base64Screenshot(context.Background())
	if err != nil || encoded != base64.StdEncoding.EncodeToString(data) {
		t.Fatalf("memory transform = %q, %v", encoded, err)
	}
	messages, err := page.ConsoleMessages(context.Background())
	if err != nil || len(messages) != 1 || messages[0].Message != "saved diagnostic" {
		t.Fatalf("diagnostics = %v, %v", messages, err)
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary files leaked: %v, %v", entries, err)
	}
}

func TestFailureDiagnosticsAndCancellation(t *testing.T) {
	want := errors.New("runner failed")
	page := browsershot.HTML("").WithRunner(func(ctx context.Context, command browsershot.Command) (browsershot.Result, error) {
		return browsershot.Result{Exception: "renderer unavailable"}, want
	})
	if _, err := page.PDF(context.Background()); !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
	if page.Output().Exception != "renderer unavailable" {
		t.Fatal("lost failure diagnostics")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := page.PDF(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	if page.Output() != nil {
		t.Fatal("stale diagnostics after canceled operation")
	}
	page.WithRunner(func(ctx context.Context, command browsershot.Command) (browsershot.Result, error) {
		<-ctx.Done()
		return browsershot.Result{}, ctx.Err()
	}).Timeout(time.Millisecond)
	if _, err := page.PDF(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v", err)
	}
}

func TestBinaryDecodingAndSaveErrors(t *testing.T) {
	page := browsershot.HTML("").WithRunner(func(context.Context, browsershot.Command) (browsershot.Result, error) {
		return browsershot.Result{Value: json.RawMessage(`"%%%"`)}, nil
	})
	if _, err := page.PDF(context.Background()); err == nil {
		t.Fatal("accepted malformed binary output")
	}
	if err := page.Save(context.Background(), "without-extension"); !errors.Is(err, browsershot.ErrInvalidInput) {
		t.Fatalf("extension error = %v", err)
	}
	page.WithRunner(func(ctx context.Context, command browsershot.Command) (browsershot.Result, error) {
		data, _ := json.Marshal(base64.StdEncoding.EncodeToString([]byte("%PDF-1.7")))
		return browsershot.Result{Value: data}, nil
	})
	path := filepath.Join(t.TempDir(), "test.PDF")
	if err := page.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("saved PDF = %q", data)
	}
}
