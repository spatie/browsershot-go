package browsershot

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SetOption sets a Puppeteer option. Dotted keys address nested objects.
// Values must be JSON serializable. Validation and encoding errors surface when rendering.
func (b *Browsershot) SetOption(key string, value any) *Browsershot {
	if b.options == nil {
		b.options = map[string]any{}
	}
	object := b.options
	parts := strings.Split(key, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := object[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			object[part] = next
		}
		object = next
	}
	object[parts[len(parts)-1]] = value
	return b
}
func (b *Browsershot) appendOption(key string, value any) *Browsershot {
	items, _ := b.options[key].([]any)
	if strings, ok := b.options[key].([]string); ok {
		for _, item := range strings {
			items = append(items, item)
		}
	}
	return b.SetOption(key, append(items, value))
}

func (b *Browsershot) SetNodeBinary(path string) *Browsershot        { b.node = path; return b }
func (b *Browsershot) SetNpmBinary(path string) *Browsershot         { b.npm = path; return b }
func (b *Browsershot) SetBinPath(path string) *Browsershot           { b.bin = path; return b }
func (b *Browsershot) SetNodeModulePath(path string) *Browsershot    { b.modulePath = path; return b }
func (b *Browsershot) SetIncludePath(path string) *Browsershot       { b.includePath = path; return b }
func (b *Browsershot) SetCustomTempPath(path string) *Browsershot    { b.tempPath = path; return b }
func (b *Browsershot) SetNodeEnv(env map[string]string) *Browsershot { b.nodeEnv = env; return b }
func (b *Browsershot) SetChromePath(path string) *Browsershot {
	return b.SetOption("executablePath", path)
}
func (b *Browsershot) SetEnvironmentOptions(env map[string]string) *Browsershot {
	return b.SetOption("env", env)
}
func (b *Browsershot) WriteOptionsToFile() *Browsershot { b.writeOptions = true; return b }

func (b *Browsershot) Post(fields map[string]string) *Browsershot { b.post = fields; return b }
func (b *Browsershot) UseCookies(cookies map[string]string, domain ...string) *Browsershot {
	host := ""
	if parsed, err := url.Parse(b.source); err == nil {
		host = parsed.Hostname()
	}
	if len(domain) > 0 {
		host = domain[0]
	}
	for name, value := range cookies {
		b.appendOption("cookies", map[string]string{"name": name, "value": value, "domain": host})
	}
	return b
}
func (b *Browsershot) SetExtraHTTPHeaders(headers map[string]string) *Browsershot {
	return b.SetOption("extraHTTPHeaders", headers)
}
func (b *Browsershot) SetExtraNavigationHTTPHeaders(headers map[string]string) *Browsershot {
	return b.SetOption("extraNavigationHTTPHeaders", headers)
}
func (b *Browsershot) Authenticate(username, password string) *Browsershot {
	return b.SetOption("authentication", map[string]string{"username": username, "password": password})
}

type ClickOptions struct {
	Button string        `json:"button"`
	Count  int           `json:"clickCount"`
	Delay  time.Duration `json:"-"`
}

func (b *Browsershot) click(key, selector string, options []ClickOptions) *Browsershot {
	config := ClickOptions{Button: "left", Count: 1}
	if len(options) > 0 {
		config = options[0]
		if config.Button == "" {
			config.Button = "left"
		}
		if config.Count == 0 {
			config.Count = 1
		}
	}
	return b.appendOption(key, map[string]any{"selector": selector, "button": config.Button, "clickCount": config.Count, "delay": config.Delay.Milliseconds()})
}
func (b *Browsershot) Click(selector string, options ...ClickOptions) *Browsershot {
	return b.click("clicks", selector, options)
}
func (b *Browsershot) LocatorClick(selector string, options ...ClickOptions) *Browsershot {
	return b.click("locatorClicks", selector, options)
}
func (b *Browsershot) SelectOption(selector, value string) *Browsershot {
	return b.appendOption("selects", map[string]string{"selector": selector, "value": value})
}
func (b *Browsershot) Type(selector, text string, delay ...time.Duration) *Browsershot {
	var ms int64
	if len(delay) > 0 {
		ms = delay[0].Milliseconds()
	}
	return b.appendOption("types", map[string]any{"selector": selector, "text": text, "delay": ms})
}
func (b *Browsershot) WaitUntilNetworkIdle(strict ...bool) *Browsershot {
	value := "networkidle0"
	if len(strict) > 0 && !strict[0] {
		value = "networkidle2"
	}
	return b.SetOption("waitUntil", value)
}

// WaitForFunction uses animation-frame polling by default. Set functionPolling to "mutation"
// or a millisecond interval through SetOption to use another Puppeteer polling mode.
func (b *Browsershot) WaitForFunction(expression string) *Browsershot {
	return b.SetOption("function", expression).SetOption("functionPolling", "raf")
}
func (b *Browsershot) WaitForSelector(selector string, options ...map[string]any) *Browsershot {
	b.SetOption("waitForSelector", selector)
	if len(options) > 0 {
		b.SetOption("waitForSelectorOptions", options[0])
	}
	return b
}
func (b *Browsershot) EvaluateOnNewDocument(script string) *Browsershot {
	return b.SetOption("evaluateOnNewDocument", script)
}
func (b *Browsershot) AddScriptTag(options map[string]string) *Browsershot {
	return b.SetOption("addScriptTag", options)
}
func (b *Browsershot) AddStyleTag(options map[string]string) *Browsershot {
	return b.SetOption("addStyleTag", options)
}
func (b *Browsershot) Delay(delay time.Duration) *Browsershot {
	return b.SetOption("delay", delay.Milliseconds())
}
func (b *Browsershot) Timeout(timeout time.Duration) *Browsershot {
	b.timeout = timeout
	return b.SetOption("timeout", timeout.Milliseconds())
}
func (b *Browsershot) ProtocolTimeout(timeout time.Duration) *Browsershot {
	return b.SetOption("protocolTimeout", timeout.Milliseconds())
}

func (b *Browsershot) WindowSize(width, height int) *Browsershot {
	return b.SetOption("viewport.width", width).SetOption("viewport.height", height)
}
func (b *Browsershot) DeviceScaleFactor(scale int) *Browsershot {
	return b.SetOption("viewport.deviceScaleFactor", max(1, min(3, scale)))
}
func (b *Browsershot) FullPage() *Browsershot { return b.SetOption("fullPage", true) }
func (b *Browsershot) Clip(x, y, width, height int) *Browsershot {
	return b.SetOption("clip", map[string]int{"x": x, "y": y, "width": width, "height": height})
}
func (b *Browsershot) Select(selector string, index ...int) *Browsershot {
	value := 0
	if len(index) > 0 {
		value = index[0]
	}
	return b.SetOption("selector", selector).SelectorIndex(value)
}
func (b *Browsershot) SelectorIndex(index int) *Browsershot {
	return b.SetOption("selectorIndex", index)
}
func (b *Browsershot) SetScreenshotType(format string, quality ...int) *Browsershot {
	b.SetOption("type", format)
	if len(quality) > 0 {
		b.SetOption("quality", quality[0])
	}
	return b
}
func (b *Browsershot) ShowBackground() *Browsershot {
	return b.SetOption("printBackground", true).SetOption("omitBackground", false)
}
func (b *Browsershot) HideBackground() *Browsershot {
	return b.SetOption("printBackground", false).SetOption("omitBackground", true)
}
func (b *Browsershot) TransparentBackground() *Browsershot {
	return b.SetOption("omitBackground", true)
}
func (b *Browsershot) TaggedPDF() *Browsershot { return b.SetOption("tagged", true) }
func (b *Browsershot) ShowBrowserHeaderAndFooter() *Browsershot {
	return b.SetOption("displayHeaderFooter", true)
}
func (b *Browsershot) HideBrowserHeaderAndFooter() *Browsershot {
	return b.SetOption("displayHeaderFooter", false)
}
func (b *Browsershot) HeaderHTML(value string) *Browsershot {
	return b.SetOption("headerTemplate", value)
}
func (b *Browsershot) FooterHTML(value string) *Browsershot {
	return b.SetOption("footerTemplate", value)
}
func (b *Browsershot) HideHeader() *Browsershot { return b.HeaderHTML("<p></p>") }
func (b *Browsershot) HideFooter() *Browsershot { return b.FooterHTML("<p></p>") }
func (b *Browsershot) Landscape(enabled ...bool) *Browsershot {
	return b.SetOption("landscape", boolOption(enabled))
}
func (b *Browsershot) Mobile(enabled ...bool) *Browsershot {
	return b.SetOption("viewport.isMobile", boolOption(enabled))
}
func (b *Browsershot) Touch(enabled ...bool) *Browsershot {
	return b.SetOption("viewport.hasTouch", boolOption(enabled))
}
func boolOption(values []bool) bool { return len(values) == 0 || values[0] }
func (b *Browsershot) Margins(top, right, bottom, left float64, unit ...string) *Browsershot {
	u := "mm"
	if len(unit) > 0 {
		u = unit[0]
	}
	return b.SetOption("margin", map[string]string{"top": fmt.Sprint(top) + u, "right": fmt.Sprint(right) + u, "bottom": fmt.Sprint(bottom) + u, "left": fmt.Sprint(left) + u})
}
func (b *Browsershot) PaperSize(width, height float64, unit ...string) *Browsershot {
	u := "mm"
	if len(unit) > 0 {
		u = unit[0]
	}
	return b.SetOption("width", fmt.Sprint(width)+u).SetOption("height", fmt.Sprint(height)+u)
}
func (b *Browsershot) Format(format string) *Browsershot { return b.SetOption("format", format) }
func (b *Browsershot) Scale(scale float64) *Browsershot  { return b.SetOption("scale", scale) }
func (b *Browsershot) Pages(ranges string) *Browsershot  { return b.SetOption("pageRanges", ranges) }
func (b *Browsershot) InitialPageNumber(page int) *Browsershot {
	return b.SetOption("initialPageNumber", page-1).Pages(strconv.Itoa(page) + "-")
}
func (b *Browsershot) IgnoreHTTPSErrors() *Browsershot {
	return b.SetOption("acceptInsecureCerts", true)
}
func (b *Browsershot) AllowLocalFileAccess(enabled ...bool) *Browsershot {
	return b.SetOption("allowLocalFileAccess", boolOption(enabled))
}
func (b *Browsershot) PreventUnsuccessfulResponse(enabled ...bool) *Browsershot {
	return b.SetOption("preventUnsuccessfulResponse", boolOption(enabled))
}
func (b *Browsershot) DismissDialogs() *Browsershot    { return b.SetOption("dismissDialogs", true) }
func (b *Browsershot) DisableJavascript() *Browsershot { return b.SetOption("disableJavascript", true) }
func (b *Browsershot) DisableImages() *Browsershot     { return b.SetOption("disableImages", true) }
func (b *Browsershot) DisableCaptureURLs() *Browsershot {
	return b.SetOption("disableCaptureURLS", true)
}
func (b *Browsershot) DisableRedirects() *Browsershot       { return b.SetOption("disableRedirects", true) }
func (b *Browsershot) BlockURLs(urls []string) *Browsershot { return b.SetOption("blockUrls", urls) }
func (b *Browsershot) BlockDomains(domains []string) *Browsershot {
	return b.SetOption("blockDomains", domains)
}
func (b *Browsershot) UserAgent(agent string) *Browsershot { return b.SetOption("userAgent", agent) }

// Device applies Puppeteer's device viewport. Call WindowSize afterward to override it.
func (b *Browsershot) Device(device string) *Browsershot {
	delete(b.options, "viewport")
	return b.SetOption("device", device)
}
func (b *Browsershot) EmulateMedia(media string) *Browsershot {
	return b.SetOption("emulateMedia", media)
}
func (b *Browsershot) EmulateMediaFeatures(features []map[string]string) *Browsershot {
	return b.SetOption("emulateMediaFeatures", features)
}
func (b *Browsershot) NewHeadless() *Browsershot { return b.SetOption("newHeadless", true) }
func (b *Browsershot) AddChromiumArguments(args ...string) *Browsershot {
	for _, arg := range args {
		b.appendOption("args", "--"+strings.TrimLeft(arg, "-"))
	}
	return b
}
func (b *Browsershot) NoSandbox() *Browsershot { return b.AddChromiumArguments("no-sandbox") }
func (b *Browsershot) SetProxyServer(proxy string) *Browsershot {
	return b.AddChromiumArguments("proxy-server=" + proxy)
}
func (b *Browsershot) UserDataDir(path string) *Browsershot {
	return b.AddChromiumArguments("user-data-dir=" + path)
}
func (b *Browsershot) SetRemoteInstance(host string, port int) *Browsershot {
	return b.SetOption("remoteInstanceUrl", "http://"+net.JoinHostPort(host, strconv.Itoa(port)))
}
func (b *Browsershot) SetWSEndpoint(endpoint string) *Browsershot {
	return b.SetOption("browserWSEndpoint", endpoint)
}
func (b *Browsershot) ThrowOnRemoteConnectionError(enabled ...bool) *Browsershot {
	return b.SetOption("throwOnRemoteConnectionError", boolOption(enabled))
}
func (b *Browsershot) UsePipe() *Browsershot { return b.SetOption("pipe", true) }
func (b *Browsershot) SetContentURL(value string) *Browsershot {
	return b.SetOption("contentUrl", value)
}
