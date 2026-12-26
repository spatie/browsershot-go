package browsershot_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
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
	"runtime"
	"strings"
	"sync/atomic"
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
	var logs []string
	for _, message := range messages {
		if message.Type == "log" {
			logs = append(logs, message.Message)
		}
	}
	if err != nil || len(logs) != 1 || logs[0] != "hello browser" {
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
	downloads := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/download" {
			w.Header().Set("Content-Disposition", `attachment; filename="fixture.txt"`)
			fmt.Fprint(w, "download fixture")
			return
		}
		fmt.Fprint(w, `<a href="/download" download>download</a>`)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "-e", `
const p = require('puppeteer');
(async () => {
    const browser = await p.launch({headless:true, args:['--no-sandbox'], executablePath:process.env.BROWSERSHOT_CHROME_PATH || undefined,
        downloadBehavior:{policy:'allow',downloadPath:process.env.BROWSERSHOT_TEST_DOWNLOADS}});
    const [seed] = await browser.pages();
    await seed.goto(process.env.BROWSERSHOT_TEST_URL);
    await seed.setCookie({name:'session',value:'ambient',url:process.env.BROWSERSHOT_TEST_URL});
    await seed.evaluate(() => localStorage.setItem('fixture','ambient'));
    console.log(browser.wsEndpoint());
    process.stdin.once('data', async () => { await browser.close(); process.exit(0); });
})().catch(error => { console.error(error); process.exit(1); });`)
	cmd.Env = os.Environ()
	cmd.Env = append(cmd.Env, "BROWSERSHOT_TEST_URL="+server.URL, "BROWSERSHOT_TEST_DOWNLOADS="+downloads)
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
	page.SetURL(server.URL)
	var state string
	if err := page.Evaluate(ctx, `document.cookie + (localStorage.getItem('fixture') || '')`, &state); err != nil || state != "" {
		t.Fatalf("ambient remote state = %q, %v", state, err)
	}
	if err := page.UseCookies(map[string]string{"session": "explicit"}).Evaluate(ctx, `localStorage.setItem('fixture','render');document.cookie`, &state); err != nil || state != "session=explicit" {
		t.Fatalf("explicit remote cookies = %q, %v", state, err)
	}
	page = browser(t).SetURL(server.URL).SetWSEndpoint(endpoint).ThrowOnRemoteConnectionError()
	if err := page.Evaluate(ctx, `document.cookie + (localStorage.getItem('fixture') || '')`, &state); err != nil || state != "" {
		t.Fatalf("state from previous render = %q, %v", state, err)
	}
	for _, allow := range []bool{false, true} {
		page = browser(t).SetURL(server.URL).SetWSEndpoint(endpoint).ThrowOnRemoteConnectionError().Click("a").Delay(500 * time.Millisecond)
		if allow {
			page.SetOption("downloadBehavior", map[string]string{"policy": "allow", "downloadPath": downloads})
		}
		if _, err := page.BodyHTML(ctx); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(downloads, "fixture.txt"))
		if (!allow && !errors.Is(err, os.ErrNotExist)) || (allow && (err != nil || string(data) != "download fixture")) {
			t.Fatalf("remote download allow=%t, data=%q, %v", allow, data, err)
		}
	}
	page = browser(t).SetHTML("<p>remote cleanup</p>").SetWSEndpoint(endpoint).ThrowOnRemoteConnectionError().Select(".missing")
	if _, err := page.Screenshot(ctx); !errors.Is(err, browsershot.ErrElementNotFound) {
		t.Fatalf("remote failed render = %v", err)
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
	targets, err := http.Get("http://" + parsed.Host + "/json/list")
	if err != nil {
		t.Fatal(err)
	}
	defer targets.Body.Close()
	var pages []struct{ URL string }
	if err := json.NewDecoder(targets.Body).Decode(&pages); err != nil || len(pages) != 1 || pages[0].URL != server.URL+"/" {
		t.Fatalf("remote targets after cleanup = %v, %v", pages, err)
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

func TestBrowserOptionsTransport(t *testing.T) {
	for _, file := range []bool{false, true} {
		t.Run(fmt.Sprintf("file=%t", file), func(t *testing.T) {
			page := browser(t)
			dir := t.TempDir()
			script := filepath.Join(dir, "runner.cjs")
			if err := os.WriteFile(script, []byte(`
const fs = require('fs');
const path = require('path');
const arg = process.argv[2];
const input = arg === '-' ? 0 : new URL(arg.substring(3));
const command = JSON.parse(fs.readFileSync(input));
const dirs = fs.readdirSync(command.options.temp).filter(name => name.startsWith('browsershot-'));
const privateDirs = dirs.every(name => (fs.statSync(path.join(command.options.temp, name)).mode & 0o077) === 0);
const privateFile = arg === '-' || (fs.statSync(input).mode & 0o077) === 0;
console.log(JSON.stringify({result: {argument:arg, value:command.options.value, privateDirs, privateFile}}));
`), 0600); err != nil {
				t.Fatal(err)
			}
			page.SetHTML("<p>transport</p>").SetCustomTempPath(dir).SetBinPath(script).
				SetOption("temp", dir).SetOption("value", "render value")
			if file {
				page.WriteOptionsToFile()
			}
			var result struct {
				Argument, Value          string
				PrivateDirs, PrivateFile bool
			}
			if err := page.Evaluate(context.Background(), "null", &result); err != nil {
				t.Fatal(err)
			}
			if result.Value != "render value" || strings.Contains(result.Argument, "render value") || (!file && result.Argument != "-") || (file && !strings.HasPrefix(result.Argument, "-f file:")) {
				t.Fatalf("transport = %+v", result)
			}
			if runtime.GOOS != "windows" && (!result.PrivateDirs || !result.PrivateFile) {
				t.Fatalf("temporary permissions = %+v", result)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 || entries[0].Name() != "runner.cjs" {
				t.Fatalf("temporary cleanup = %v, %v", entries, err)
			}
		})
	}
}

func TestBrowserNavigationScope(t *testing.T) {
	ctx := context.Background()
	var otherHeader, otherAuth atomic.Bool
	var otherPost atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Navigation") != "" {
			otherHeader.Store(true)
		}
		if r.Header.Get("Authorization") != "" {
			otherAuth.Store(true)
		}
		if r.Method == "POST" {
			otherPost.Add(1)
		}
		if r.URL.Path == "/auth" && r.Header.Get("Authorization") == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="fixture"`)
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, "<body>other origin</body>")
	}))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/frames":
			fmt.Fprintf(w, `<iframe src="/echo"></iframe><iframe src="%s/echo"></iframe><iframe src="%s/auth"></iframe>`, other.URL, other.URL)
		case "/auth":
			if _, _, ok := r.BasicAuth(); !ok {
				w.Header().Set("WWW-Authenticate", `Basic realm="fixture"`)
				w.WriteHeader(401)
				return
			}
			fmt.Fprintf(w, `<body>authenticated<iframe src="%s/auth"></iframe></body>`, other.URL)
		case "/same":
			http.Redirect(w, r, "/echo", 307)
		case "/other":
			http.Redirect(w, r, other.URL+"/echo", 307)
		case "/redirect":
			http.Redirect(w, r, other.URL+"/echo", 302)
		case "/click":
			fmt.Fprint(w, `<a href="/echo">next</a>`)
		default:
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			fmt.Fprintf(w, `<body>%s|%s|%s</body>`, r.Method, r.FormValue("field"), r.Header.Get("X-Navigation"))
		}
	}))
	defer server.Close()

	page := browser(t).SetURL(server.URL+"/frames").SetExtraNavigationHTTPHeaders(map[string]string{"X-Navigation": "render"}).Authenticate("fixture", "password")
	var frame string
	if err := page.Evaluate(ctx, `document.querySelector('iframe').contentDocument.body.textContent`, &frame); err != nil || frame != "GET||render" {
		t.Fatalf("same-origin frame = %q, %v", frame, err)
	}
	for _, interception := range []bool{false, true} {
		page = browser(t).SetURL(server.URL+"/auth").Authenticate("fixture", "password")
		if interception {
			page.SetExtraNavigationHTTPHeaders(map[string]string{"X-Navigation": "render"})
		}
		body, err := page.BodyHTML(ctx)
		if err != nil || !strings.Contains(body, "authenticated") {
			t.Fatalf("authentication with interception %t = %q, %v", interception, body, err)
		}
	}
	for _, path := range []string{"/same", "/other", "/redirect", "/click"} {
		page = browser(t).SetURL(server.URL + path).Post(map[string]string{"field": "raw + café"}).SetExtraNavigationHTTPHeaders(map[string]string{"X-Navigation": "render"})
		if path == "/click" {
			page.Click("a").WaitForFunction(`document.body.textContent.startsWith('GET|')`)
		}
		body, err := page.BodyHTML(ctx)
		if path == "/other" {
			if err == nil {
				t.Fatal("cross-origin repeated POST was not stopped")
			}
		} else if err != nil {
			t.Fatal(err)
		} else if path == "/same" && !strings.Contains(body, "POST|raw + café|render") {
			t.Fatalf("same-origin repeated POST = %q", body)
		} else if path == "/click" && !strings.Contains(body, "GET||render") {
			t.Fatalf("later navigation = %q", body)
		}
	}
	if otherHeader.Load() || otherAuth.Load() || otherPost.Load() != 0 {
		t.Fatalf("other origin received header=%t auth=%t posts=%d", otherHeader.Load(), otherAuth.Load(), otherPost.Load())
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != "Basic Zml4dHVyZTpwYXNzd29yZA==" {
			w.Header().Set("Proxy-Authenticate", `Basic realm="proxy fixture"`)
			w.WriteHeader(407)
			return
		}
		fmt.Fprint(w, "<body>proxy authenticated</body>")
	}))
	defer proxy.Close()
	page = browser(t).SetURL("http://fixture.test").SetProxyServer(proxy.URL).Authenticate("fixture", "password")
	if body, err := page.BodyHTML(ctx); err != nil || !strings.Contains(body, "proxy authenticated") {
		t.Fatalf("proxy authentication = %q, %v", body, err)
	}
}

func TestBrowserRedirectAndDomainRules(t *testing.T) {
	ctx := context.Background()
	var visits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/script":
			fmt.Fprint(w, `<p>original</p><script>location.replace('/destination')</script>`)
		case "/meta":
			fmt.Fprint(w, `<meta http-equiv="refresh" content="0;url=/destination"><p>original</p>`)
		case "/http":
			http.Redirect(w, r, "/destination", 302)
		case "/link":
			fmt.Fprint(w, `<a href="/destination">next</a>`)
		case "/destination":
			visits.Add(1)
			fmt.Fprint(w, "destination")
		default:
			fmt.Fprint(w, "<p>original</p>")
		}
	}))
	defer server.Close()
	for _, path := range []string{"/script", "/meta", "/http"} {
		page := browser(t).SetURL(server.URL + path).DisableRedirects().Delay(100 * time.Millisecond)
		body, err := page.BodyHTML(ctx)
		if path != "/http" && (err != nil || !strings.Contains(body, "original")) {
			t.Fatalf("%s = %q, %v", path, body, err)
		}
		if path == "/http" && err == nil {
			t.Fatal("HTTP redirect was not stopped")
		}
	}
	if visits.Load() != 0 {
		t.Fatalf("redirect destination visits = %d", visits.Load())
	}
	// A normal render still follows a page navigation.
	if _, err := browser(t).SetURL(server.URL + "/script").Delay(100 * time.Millisecond).BodyHTML(ctx); err != nil || visits.Load() != 1 {
		t.Fatalf("navigation control visits=%d, %v", visits.Load(), err)
	}
	if _, err := browser(t).SetURL(server.URL + "/link").DisableRedirects().Click("a").WaitForFunction(`document.body.textContent === 'destination'`).BodyHTML(ctx); err != nil || visits.Load() != 2 {
		t.Fatalf("explicit click visits=%d, %v", visits.Load(), err)
	}
	for _, domain := range []string{"localhost", "LOCALHOST."} {
		page := browser(t).SetURL(strings.Replace(server.URL, "127.0.0.1", "localhost.", 1)).BlockDomains([]string{domain})
		if _, err := page.BodyHTML(ctx); err == nil {
			t.Fatalf("domain %q was not blocked", domain)
		}
	}
	var upgrades atomic.Int32
	ws := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") == "websocket" {
			upgrades.Add(1)
		}
		http.Error(w, "fixture endpoint", 400)
	}))
	defer ws.Close()
	for _, blocked := range []bool{false, true} {
		page := browser(t).SetURL(server.URL).AddScriptTag(map[string]string{"content": fmt.Sprintf(`window.wsDone=false;const ws=new WebSocket(%q);ws.onerror=()=>window.wsDone=true`, strings.Replace(strings.Replace(ws.URL, "http:", "ws:", 1), "127.0.0.1", "localhost.", 1))}).WaitForFunction("window.wsDone")
		if blocked {
			page.BlockDomains([]string{"LOCALHOST"})
		}
		if _, err := page.BodyHTML(ctx); err != nil {
			t.Fatal(err)
		}
		if upgrades.Load() != 1 {
			t.Fatalf("WebSocket blocked=%t, upgrade requests=%d", blocked, upgrades.Load())
		}
	}
}

func TestBrowserSuppliedHTMLWindows(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/window" {
			t.Error("new-window request reached the server")
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	for _, headless := range []bool{false, true} {
		for _, source := range []string{"html", "contentURL", "localAssets"} {
			page := browser(t).SetOption("newHeadless", headless).SetHTML(fmt.Sprintf(`<button onclick='window.open(%q)'>open</button>`, server.URL+"/window")).Click("button").Delay(100 * time.Millisecond)
			if source == "contentURL" {
				page.SetContentURL(server.URL)
			}
			if source == "localAssets" {
				page.AllowLocalFileAccess()
			}
			var closed bool
			if err := page.Evaluate(ctx, `window.open('about:blank') === null`, &closed); err != nil || !closed {
				t.Fatalf("supplied HTML source=%s newHeadless=%t, blocked=%t, %v", source, headless, closed, err)
			}
		}
	}
}

func TestBrowserDiagnosticLimits(t *testing.T) {
	page := browser(t).Timeout(60 * time.Second).SetHTML(`<script>window.done=false;Promise.all(Array.from({length:10005},(_,i)=>fetch('data:text/plain,'+i))).then(()=>window.done=true)</script>`).WaitForFunction("window.done")
	if _, err := page.BodyHTML(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(page.Output().Requests) != 10000 {
		t.Fatalf("request entries = %d", len(page.Output().Requests))
	}
	page = browser(t).SetHTML(`<script>for(let i=0;i<40;i++) console.log('a'.repeat(99999)+'😀');setTimeout(()=>{throw new Error('e'.repeat(10010))},0)</script>`).Delay(100 * time.Millisecond)
	if _, err := page.BodyHTML(context.Background()); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(page.Output().ConsoleMessages)
	if err != nil || len(encoded) > 2*1024*1024+10001 || len(page.Output().ConsoleMessages) >= 40 {
		t.Fatalf("console bytes=%d entries=%d, %v", len(encoded), len(page.Output().ConsoleMessages), err)
	}
	var found bool
	for _, message := range page.Output().ConsoleMessages {
		if message.Type == "log" {
			found = true
			if message.Message != strings.Repeat("a", 99999) {
				t.Fatalf("console string length=%d", len(message.Message))
			}
		}
	}
	if !found || len(page.Output().PageErrors) != 1 || len(page.Output().PageErrors[0].Message) != 10000 {
		t.Fatalf("diagnostic truncation: logs=%t errors=%v", found, page.Output().PageErrors)
	}
}

func TestBrowserDownloadDefaults(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/download" {
			requests.Add(1)
			w.Header().Set("Content-Disposition", `attachment; filename="fixture.txt"`)
			fmt.Fprint(w, "download fixture")
			return
		}
		fmt.Fprint(w, `<a href="/download" download>download</a>`)
	}))
	defer server.Close()
	for _, allow := range []bool{false, true} {
		home := t.TempDir()
		downloads := filepath.Join(home, "Downloads")
		page := browser(t).SetURL(server.URL).SetEnvironmentOptions(map[string]string{"HOME": home, "USERPROFILE": home}).Click("a").Delay(500 * time.Millisecond)
		if allow {
			page.SetOption("downloadBehavior", map[string]string{"policy": "allow", "downloadPath": downloads})
		}
		if _, err := page.BodyHTML(context.Background()); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(downloads, "fixture.txt"))
		if (!allow && !errors.Is(err, os.ErrNotExist)) || (allow && (err != nil || string(data) != "download fixture")) {
			t.Fatalf("local download allow=%t, data=%q, %v", allow, data, err)
		}
	}
	if requests.Load() != 2 {
		t.Fatalf("download requests = %d", requests.Load())
	}
}
