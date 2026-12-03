package browsershot_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spatie/browsershot-go"
)

func browser(t *testing.T) *browsershot.Browsershot {
	t.Helper()
	if os.Getenv("BROWSERSHOT_INTEGRATION") != "1" {
		t.Skip("set BROWSERSHOT_INTEGRATION=1 with Node, Puppeteer and Chrome installed")
	}
	page := browsershot.New().NewHeadless().NoSandbox().Timeout(25 * time.Second)
	if path := os.Getenv("BROWSERSHOT_CHROME_PATH"); path != "" {
		page.SetChromePath(path)
	}
	if path := os.Getenv("BROWSERSHOT_NODE_MODULE_PATH"); path != "" {
		page.SetNodeModulePath(path)
	}
	return page
}

func TestBrowserRendering(t *testing.T) {
	ctx := context.Background()
	page := browser(t).SetHTML(`<style>body{margin:0;background:#123456}.box{width:91px;height:37px;background:#cd4123}</style><div class="box"></div><div class="box" style="width:63px;height:29px"></div>`).WindowSize(231, 127)
	data, err := page.Screenshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 231 || img.Bounds().Dy() != 127 {
		t.Fatalf("viewport = %v", img.Bounds())
	}
	if got := color.NRGBAModel.Convert(img.At(150, 90)).(color.NRGBA); got != (color.NRGBA{0x12, 0x34, 0x56, 255}) {
		t.Fatalf("background = %v", got)
	}
	data, err = page.Select(".box", 1).DeviceScaleFactor(2).Screenshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	img, _, err = image.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != 126 || img.Bounds().Dy() != 58 {
		t.Fatalf("element screenshot = %v, %v", img, err)
	}
	data, err = page.SetScreenshotType("jpeg", 83).Screenshot(ctx)
	if err != nil || !bytes.HasPrefix(data, []byte{0xff, 0xd8}) {
		t.Fatalf("JPEG = %x, %v", data[:min(10, len(data))], err)
	}
	page = browser(t).SetHTML(`<h1>Go PDF fixture</h1>`).Format("A4").Margins(11, 7, 17, 5).Landscape().Scale(0.8).
		ShowBackground().TaggedPDF().ShowBrowserHeaderAndFooter().HeaderHTML(`<span style="font-size:10px">Go header <span class="pageNumber"></span></span>`).FooterHTML(`<span style="font-size:10px">Go footer</span>`)
	data, err = page.PDF(ctx)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("PDF = %q, %v", data[:min(20, len(data))], err)
	}
	if os.Getenv("BROWSERSHOT_CAPTURE_DIR") != "" {
		if err := os.WriteFile(filepath.Join(os.Getenv("BROWSERSHOT_CAPTURE_DIR"), "sample.pdf"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	page = browser(t).SetHTML(`<h1 style="font:36px sans-serif;color:#173f35">Browsershot for Go</h1><p style="font:20px sans-serif">HTML → PNG and PDF, rendered by Chrome.</p>`).WindowSize(700, 200)
	data, err = page.Screenshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("BROWSERSHOT_CAPTURE_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "sample.png"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBrowserInteractionsAndDiagnostics(t *testing.T) {
	ctx := context.Background()
	page := browser(t).SetHTML(`<input id="name"><select id="state"><option value="BE">Belgium</option><option value="NL">Netherlands</option></select><button onclick="document.querySelector('#result').textContent = nameField.value + ':' + document.querySelector('#state').value">Save</button><output id="result"></output><script>const nameField=document.querySelector('#name'); console.log('hello browser'); setTimeout(()=>{throw new Error('fixture failure')},10)</script>`).
		Type("#name", "Freek").SelectOption("#state", "NL").Click("button").WaitForFunction(`document.querySelector('#result').textContent === 'Freek:NL'`).WaitForSelector("#result", map[string]any{"visible": true})
	var result string
	if err := page.Evaluate(ctx, `document.querySelector('#result').textContent`, &result); err != nil || result != "Freek:NL" {
		t.Fatalf("interaction = %q, %v", result, err)
	}
	messages, err := page.ConsoleMessages(ctx)
	if err != nil || len(messages) != 1 || messages[0].Message != "hello browser" {
		t.Fatalf("console = %v, %v", messages, err)
	}
	errors, err := page.PageErrors(ctx)
	if err != nil || len(errors) != 1 || errors[0].Message != "fixture failure" {
		t.Fatalf("page errors = %v, %v", errors, err)
	}
	page = browser(t).SetHTML(`<script>window.loaded=window.beforePage</script>`).EvaluateOnNewDocument(`window.beforePage = 42`).AddScriptTag(map[string]string{"content": "window.loaded += 7"}).AddStyleTag(map[string]string{"content": "body{color:rgb(12, 34, 56)}"})
	var state struct {
		Loaded int
		Color  string
	}
	if err := page.Evaluate(ctx, `({Loaded:window.loaded, Color:getComputedStyle(document.body).color})`, &state); err != nil || state.Loaded != 49 || state.Color != "rgb(12, 34, 56)" {
		t.Fatalf("injected scripts = %+v, %v", state, err)
	}
}

func TestBrowserHTTPAndPOST(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/post":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			fmt.Fprintf(w, `<body>%s|%s|%s|%s<script src="/asset"></script></body>`, r.Method, r.FormValue("a & b"), r.Header.Get("X-Navigation"), r.Header.Get("Cookie"))
		case "/asset":
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprintf(w, `window.assetMethod=%q;window.assetNavigation=%q`, r.Method, r.Header.Get("X-Navigation"))
		case "/redirect":
			http.Redirect(w, r, "/post", http.StatusFound)
		case "/missing":
			http.Error(w, "missing", 404)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	page := browser(t).SetURL(server.URL + "/post").Post(map[string]string{"a & b": "c+d = café"}).UseCookies(map[string]string{"session": "yes"}).SetExtraNavigationHTTPHeaders(map[string]string{"X-Navigation": "only-main"}).WriteOptionsToFile()
	var result struct{ Text, Method, Navigation string }
	if err := page.Evaluate(ctx, `({Text:document.body.textContent, Method:window.assetMethod, Navigation:window.assetNavigation})`, &result); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.Text, "POST|c+d = café|only-main|session=yes") || result.Method != "GET" || result.Navigation != "" {
		t.Fatalf("POST and headers = %+v", result)
	}
	page = browser(t).SetURL(server.URL + "/redirect")
	history, err := page.RedirectHistory(ctx)
	if err != nil || len(history) != 2 || history[0].Status != 302 || history[1].Status != 200 {
		t.Fatalf("redirects = %v, %v", history, err)
	}
	requests, err := page.TriggeredRequests(ctx)
	if err != nil || len(requests) < 3 {
		t.Fatalf("requests = %v, %v", requests, err)
	}
	page = browser(t).SetURL(server.URL + "/missing").PreventUnsuccessfulResponse()
	if _, err := page.BodyHTML(ctx); !errors.Is(err, browsershot.ErrUnsuccessfulResponse) {
		t.Fatalf("HTTP error = %v", err)
	}
	if page.Output() == nil || len(page.Output().FailedRequests) == 0 || page.Output().FailedRequests[0].Status != 404 {
		t.Fatalf("failure diagnostics = %+v", page.Output())
	}
}

func TestBrowserLocalFilesAndContentURL(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "local asset.png")
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 13, 7))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	slashPath := filepath.ToSlash(path)
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	fileURL := (&url.URL{Scheme: "file", Path: slashPath}).String()
	markup := fmt.Sprintf(`<img id="asset" src="%s">`, fileURL)
	var width int
	page := browser(t).SetHTML(markup)
	if err := page.Evaluate(ctx, `document.querySelector('#asset').naturalWidth`, &width); err != nil || width != 0 {
		t.Fatalf("local file was not blocked: %d, %v", width, err)
	}
	if err := page.AllowLocalFileAccess().Evaluate(ctx, `document.querySelector('#asset').naturalWidth`, &width); err != nil || width != 13 {
		t.Fatalf("local file opt-in: %d, %v", width, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(`<img id="asset" src="local%20asset.png">`), 0600); err != nil {
		t.Fatal(err)
	}
	page = browser(t).SetHTMLFromFilePath(filepath.Join(dir, "index.html"))
	if err := page.Evaluate(ctx, `document.querySelector('#asset').naturalWidth`, &width); err != nil || width != 13 {
		t.Fatalf("local HTML assets: %d, %v", width, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/asset.png" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(encoded.Bytes())
	}))
	defer server.Close()
	page = browser(t).SetHTML(`<img id="asset" src="/asset.png">`).SetContentURL(server.URL)
	if err := page.Evaluate(ctx, `document.querySelector('#asset').naturalWidth`, &width); err != nil || width != 13 {
		t.Fatalf("content URL assets: %d, %v", width, err)
	}
}

func TestBrowserErrorsAndTimeout(t *testing.T) {
	ctx := context.Background()
	page := browser(t).SetHTML("<h1>hello</h1>").Select(".missing")
	if _, err := page.Screenshot(ctx); !errors.Is(err, browsershot.ErrElementNotFound) {
		t.Fatalf("missing element = %v", err)
	}
	page = browser(t).SetHTML("<h1>hello</h1>").SetRemoteInstance("127.0.0.1", 1).ThrowOnRemoteConnectionError()
	if _, err := page.PDF(ctx); !errors.Is(err, browsershot.ErrRemoteConnection) {
		t.Fatalf("remote error = %v", err)
	}
	page = browser(t).SetHTML("<h1>hello</h1>").Delay(10 * time.Second).Timeout(time.Second)
	if _, err := page.Screenshot(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline = %v", err)
	}
	page = browser(t).SetHTML("<h1>pipe</h1>").UsePipe()
	value, err := page.Base64Screenshot(ctx)
	data, decodeErr := base64.StdEncoding.DecodeString(value)
	if err != nil || decodeErr != nil || !bytes.HasPrefix(data, []byte("\x89PNG")) {
		t.Fatalf("pipe output = %v, %v", err, decodeErr)
	}
}

func TestBrowserDevicesMediaAndBackground(t *testing.T) {
	ctx := context.Background()
	page := browser(t).SetHTML(`<meta name="viewport" content="width=device-width,initial-scale=1"><p>device</p>`).Device("iPhone X").
		EmulateMedia("screen").EmulateMediaFeatures([]map[string]string{{"name": "prefers-color-scheme", "value": "dark"}})
	var state struct {
		Width, Height, Ratio int
		Mobile, Dark, Screen bool
	}
	if err := page.Evaluate(ctx, `({Width:innerWidth, Height:innerHeight, Ratio:devicePixelRatio, Mobile:navigator.userAgent.includes('iPhone'), Dark:matchMedia('(prefers-color-scheme: dark)').matches, Screen:matchMedia('screen').matches})`, &state); err != nil {
		t.Fatal(err)
	}
	if state.Width != 375 || state.Height != 812 || state.Ratio != 3 || !state.Mobile || !state.Dark || !state.Screen {
		t.Fatalf("device/media state = %+v", state)
	}
	page = browser(t).SetHTML(`<style>body{margin:0;height:347px}</style>`).WindowSize(151, 91).FullPage().HideBackground()
	data, err := page.Screenshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, alpha := img.At(100, 300).RGBA()
	if img.Bounds().Dx() != 151 || img.Bounds().Dy() != 347 || alpha != 0 {
		t.Fatalf("full page/transparent = %v, alpha %d", img.Bounds(), alpha)
	}
	page = browser(t).SetHTML(`<p id="text">original</p><script>document.querySelector('#text').textContent='changed'</script>`).DisableJavascript()
	html, err := page.BodyHTML(ctx)
	if err != nil || !strings.Contains(html, `id="text">original`) {
		t.Fatalf("disabled JS = %q, %v", html, err)
	}
}

func TestBrowserRemoteConnection(t *testing.T) {
	page := browser(t).SetHTML("<h1>remote browser</h1>")
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "-e", `
const p = require('puppeteer');
(async () => {
    const browser = await p.launch({headless:true, args:['--no-sandbox'], executablePath:process.env.BROWSERSHOT_CHROME_PATH || undefined});
    console.log(browser.wsEndpoint());
    process.stdin.once('data', async () => { await browser.close(); process.exit(0); });
})().catch(error => { console.error(error); process.exit(1); });`)
	cmd.Env = os.Environ()
	if path := os.Getenv("BROWSERSHOT_NODE_MODULE_PATH"); path != "" {
		cmd.Env = append(cmd.Env, "NODE_PATH="+path)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Write([]byte("close\n")); stdin.Close(); cmd.Wait() })
	endpoint, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	endpoint = strings.TrimSpace(endpoint)
	page.SetWSEndpoint(endpoint).ThrowOnRemoteConnectionError()
	result, err := page.BodyHTML(ctx)
	if err != nil || !strings.Contains(result, "remote browser") {
		t.Fatalf("remote rendering = %q, %v", result, err)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get("http://" + parsed.Host + "/json/version")
	if err != nil {
		t.Fatalf("remote browser was closed: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("remote browser status = %d", response.StatusCode)
	}
}

func TestBrowserProcessConfiguration(t *testing.T) {
	page := browser(t)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "runner's directory")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "custom runner.cjs")
	if err := os.WriteFile(script, []byte(`process.stdout.write(JSON.stringify({result:process.env.BROWSERSHOT_TEST_VALUE}))`), 0600); err != nil {
		t.Fatal(err)
	}
	want := `spaces, quotes ' " & $(not-a-command)`
	result, err := page.SetHTML("").SetNodeBinary(filepath.Base(node)).SetIncludePath(filepath.Dir(node)).SetBinPath(script).
		SetNodeEnv(map[string]string{"BROWSERSHOT_TEST_VALUE": want}).BodyHTML(context.Background())
	if err != nil || result != want {
		t.Fatalf("custom runner/environment = %q, %v", result, err)
	}
}
