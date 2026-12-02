// Package browsershot converts web pages and HTML to images, PDFs and HTML using Puppeteer.
package browsershot

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	ErrInvalidInput         = errors.New("invalid browser input")
	ErrElementNotFound      = errors.New("element not found")
	ErrUnsuccessfulResponse = errors.New("unsuccessful HTTP response")
	ErrRemoteConnection     = errors.New("remote browser connection failed")
)

// Command is the browser runner protocol. Options use Puppeteer's names.
type Command struct {
	URL        string            `json:"url"`
	Action     string            `json:"action"`
	Options    map[string]any    `json:"options"`
	PostParams map[string]string `json:"postParams,omitempty"`
}

// Result contains the output and diagnostics of one browser operation, including failed operations.
type Result struct {
	Value           json.RawMessage  `json:"result"`
	Exception       string           `json:"exception"`
	Requests        []Request        `json:"requestsList"`
	ConsoleMessages []ConsoleMessage `json:"consoleMessages"`
	FailedRequests  []FailedRequest  `json:"failedRequests"`
	RedirectHistory []Response       `json:"redirectHistory"`
	PageErrors      []PageError      `json:"pageErrors"`
}

type Request struct {
	URL string `json:"url"`
}
type FailedRequest struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
}
type Response struct {
	URL     string            `json:"url"`
	Status  int               `json:"status"`
	Reason  string            `json:"reason"`
	Headers map[string]string `json:"headers"`
}
type ConsoleMessage struct {
	Type       string          `json:"type"`
	Message    string          `json:"message"`
	Location   json.RawMessage `json:"location"`
	StackTrace json.RawMessage `json:"stackTrace"`
}
type PageError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// BrowserError preserves the process exit code, diagnostics and a matchable error kind.
type BrowserError struct {
	Kind     error
	ExitCode int
	Message  string
}

func (e *BrowserError) Error() string { return fmt.Sprintf("browser: %v: %s", e.Kind, e.Message) }
func (e *BrowserError) Unwrap() error { return e.Kind }

// Runner replaces browser execution, for example with a container or a hosted service.
// The command's temporary HTML URL remains valid until Runner returns.
type Runner func(context.Context, Command) (Result, error)

// ImageTransform runs after screenshot capture, for in-memory and saved images alike.
// It receives and returns encoded image bytes in the selected screenshot format.
type ImageTransform func(context.Context, []byte) ([]byte, error)

// Browsershot is a mutable page builder. Use separate instances in concurrent goroutines.
// The zero value is usable after SetURL, SetHTML or SetHTMLFromFilePath.
type Browsershot struct {
	source, sourceKind                                string
	options                                           map[string]any
	post                                              map[string]string
	node, npm, bin, modulePath, includePath, tempPath string
	nodeEnv                                           map[string]string
	timeout                                           time.Duration
	runner                                            Runner
	transforms                                        []ImageTransform
	output                                            *Result
	writeOptions                                      bool
}

func New() *Browsershot                         { return (&Browsershot{}).WindowSize(800, 600) }
func URL(value string) *Browsershot             { return New().SetURL(value) }
func HTML(value string) *Browsershot            { return New().SetHTML(value) }
func HTMLFromFilePath(path string) *Browsershot { return New().SetHTMLFromFilePath(path) }
func (b *Browsershot) SetURL(value string) *Browsershot {
	b.source, b.sourceKind = strings.TrimSpace(value), "url"
	return b
}
func (b *Browsershot) SetHTML(value string) *Browsershot {
	b.source, b.sourceKind = value, "html"
	return b.HideBrowserHeaderAndFooter()
}
func (b *Browsershot) SetHTMLFromFilePath(path string) *Browsershot {
	b.source, b.sourceKind = path, "file"
	return b
}
func (b *Browsershot) WithRunner(runner Runner) *Browsershot { b.runner = runner; return b }
func (b *Browsershot) TransformImage(transform ImageTransform) *Browsershot {
	b.transforms = append(b.transforms, transform)
	return b
}

// Output returns diagnostics from the last execution. Configuration changes do not discard them.
func (b *Browsershot) Output() *Result { return b.output }

var unsafeHTML = regexp.MustCompile(`(?i)(?:(?:^|[^:])//|\\\\)\s*(?:localhost[/:\\\s]|127\.|0\.0\.0\.0[/:\\\s]|\[::1\][/:\\\s]|::1[/:\\\s])`)

func (b *Browsershot) validate() error {
	switch b.sourceKind {
	case "url":
		u, err := url.Parse(b.source)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("%w: URL must use HTTP or HTTPS", ErrInvalidInput)
		}
	case "html":
		for _, value := range []string{b.source, html.UnescapeString(b.source)} {
			if strings.Contains(strings.ToLower(value), "view-source") || unsafeHTML.MatchString(value) {
				return fmt.Errorf("%w: unsafe HTML URL", ErrInvalidInput)
			}
		}
	case "file":
		info, err := os.Stat(b.source)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("%w: HTML path is a directory", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: no URL or HTML configured", ErrInvalidInput)
	}
	return nil
}

func (b *Browsershot) execute(ctx context.Context, action string, extra map[string]any) (Result, error) {
	b.output = nil
	if err := b.validate(); err != nil {
		return Result{}, err
	}
	timeout := b.timeout
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	options := make(map[string]any, len(b.options)+len(extra))
	for key, value := range b.options {
		options[key] = value
	}
	for key, value := range extra {
		options[key] = value
	}
	source := b.source
	if b.sourceKind == "html" {
		dir, err := os.MkdirTemp(b.tempPath, "browsershot-*")
		if err != nil {
			return Result{}, err
		}
		defer os.RemoveAll(dir)
		source = filepath.Join(dir, "index.html")
		if err := os.WriteFile(source, []byte(b.source), 0600); err != nil {
			return Result{}, err
		}
		options["blockLocalFileAccess"] = true
	}
	if b.sourceKind != "url" {
		path, err := filepath.Abs(source)
		if err != nil {
			return Result{}, err
		}
		path = filepath.ToSlash(path)
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		source = (&url.URL{Scheme: "file", Path: path}).String()
	} else {
		delete(options, "contentUrl")
	}
	command := Command{URL: source, Action: action, Options: options, PostParams: b.post}
	runner := b.runner
	if runner == nil {
		runner = b.run
	}
	result, err := runner(ctx, command)
	b.output = &result
	return result, err
}

func (b *Browsershot) Screenshot(ctx context.Context) ([]byte, error) {
	options := map[string]any{}
	if _, ok := b.options["type"]; !ok {
		options["type"] = "png"
	}
	result, err := b.execute(ctx, "screenshot", options)
	if err != nil {
		return nil, err
	}
	data, err := decodeBinary(result)
	if err != nil {
		return nil, err
	}
	for _, transform := range b.transforms {
		data, err = transform(ctx, data)
		if err != nil {
			return nil, fmt.Errorf("transform screenshot: %w", err)
		}
	}
	return data, nil
}
func (b *Browsershot) PDF(ctx context.Context) ([]byte, error) {
	result, err := b.execute(ctx, "pdf", nil)
	if err != nil {
		return nil, err
	}
	return decodeBinary(result)
}
func decodeBinary(result Result) ([]byte, error) {
	var encoded string
	if err := json.Unmarshal(result.Value, &encoded); err != nil {
		return nil, fmt.Errorf("decode browser result: %w", err)
	}
	return base64.StdEncoding.DecodeString(encoded)
}
func (b *Browsershot) Base64Screenshot(ctx context.Context) (string, error) {
	data, err := b.Screenshot(ctx)
	return base64.StdEncoding.EncodeToString(data), err
}
func (b *Browsershot) Base64PDF(ctx context.Context) (string, error) {
	data, err := b.PDF(ctx)
	return base64.StdEncoding.EncodeToString(data), err
}
func (b *Browsershot) BodyHTML(ctx context.Context) (string, error) {
	result, err := b.execute(ctx, "content", nil)
	if err != nil {
		return "", err
	}
	var value string
	err = json.Unmarshal(result.Value, &value)
	return value, err
}

// Evaluate decodes a JavaScript expression's JSON result into target, as json.Unmarshal does.
func (b *Browsershot) Evaluate(ctx context.Context, expression string, target any) error {
	result, err := b.execute(ctx, "evaluate", map[string]any{"pageFunction": expression})
	if err != nil {
		return err
	}
	return json.Unmarshal(result.Value, target)
}

// Save selects PDF for .pdf paths. Image format otherwise follows SetScreenshotType, not the extension.
func (b *Browsershot) Save(ctx context.Context, path string) error {
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		return b.SavePDF(ctx, path)
	}
	if filepath.Ext(path) == "" {
		return fmt.Errorf("%w: output path needs an extension", ErrInvalidInput)
	}
	data, err := b.Screenshot(ctx)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
func (b *Browsershot) SavePDF(ctx context.Context, path string) error {
	data, err := b.PDF(ctx)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (b *Browsershot) diagnostics(ctx context.Context, action string) error {
	if b.output != nil {
		return nil
	}
	_, err := b.execute(ctx, action, nil)
	return err
}
func (b *Browsershot) TriggeredRequests(ctx context.Context) ([]Request, error) {
	if err := b.diagnostics(ctx, "requestsList"); err != nil {
		return nil, err
	}
	return b.output.Requests, nil
}
func (b *Browsershot) ConsoleMessages(ctx context.Context) ([]ConsoleMessage, error) {
	if err := b.diagnostics(ctx, "consoleMessages"); err != nil {
		return nil, err
	}
	return b.output.ConsoleMessages, nil
}
func (b *Browsershot) FailedRequests(ctx context.Context) ([]FailedRequest, error) {
	if err := b.diagnostics(ctx, "failedRequests"); err != nil {
		return nil, err
	}
	return b.output.FailedRequests, nil
}
func (b *Browsershot) RedirectHistory(ctx context.Context) ([]Response, error) {
	if err := b.diagnostics(ctx, "redirectHistory"); err != nil {
		return nil, err
	}
	return b.output.RedirectHistory, nil
}
func (b *Browsershot) PageErrors(ctx context.Context) ([]PageError, error) {
	if err := b.diagnostics(ctx, "pageErrors"); err != nil {
		return nil, err
	}
	return b.output.PageErrors, nil
}
