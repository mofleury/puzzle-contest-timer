// Browser test helpers. The package's browser tests share one headless Chrome; each test gets a page in a browser
// context of its own (storage, service workers, caches), which fails the test on any uncaught JavaScript error.
// With go test -short, browser tests are skipped: they are the slow ones. Chrome is found through CHROME_PATH, else
// chromedp's usual lookup; with no Chrome, a browser test fails rather than skips, so missing coverage always shows.
package server_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

var chrome struct {
	once sync.Once
	ctx  context.Context
	stop func()
	err  error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if chrome.stop != nil {
		chrome.stop()
	}
	os.Exit(code)
}

func sharedChrome() (context.Context, error) {
	chrome.once.Do(func() {
		options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.NoSandbox)
		if path := os.Getenv("CHROME_PATH"); path != "" {
			options = append(options, chromedp.ExecPath(path))
		}
		allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
		browser, cancelBrowser := chromedp.NewContext(allocator)
		chrome.ctx = browser
		chrome.stop = func() {
			cancelBrowser()
			cancelAllocator()
		}
		chrome.err = chromedp.Do(browser)
	})
	return chrome.ctx, chrome.err
}

// browserPage is one tab of the shared Chrome; its methods fail the test on any error.
type browserPage struct {
	t   *testing.T
	ctx context.Context
}

const (
	pageTimeout = 90 * time.Second
	waitTimeout = 6 * time.Second
)

const recordErrors = `window.jsErrors = [];
addEventListener("error", e => jsErrors.push(String(e.message)));
addEventListener("unhandledrejection", e => jsErrors.push(String(e.reason)));`

// openPage opens a blank tab with the viewport given, e.g. openPage(t, 1024, 768); navigate with p.do.
func openPage(t *testing.T, width, height int64, viewport ...chromedp.EmulateViewportOption) browserPage {
	t.Helper()
	if testing.Short() {
		t.Skip("browser test, skipped by -short")
	}
	browser, err := sharedChrome()
	if err != nil {
		t.Fatalf("cannot start Chrome: %v. Set CHROME_PATH to a Chrome or chrome-headless-shell executable.", err)
	}
	tab, closeTab := chromedp.NewContext(browser, chromedp.WithNewBrowserContext())
	t.Cleanup(closeTab)
	// The tab is created without the timeout, which would otherwise bound the tab's whole life.
	if err := chromedp.Do(tab); err != nil {
		t.Fatalf("cannot open a tab: %v", err)
	}
	ctx, cancel := context.WithTimeout(tab, pageTimeout)
	t.Cleanup(cancel)
	p := browserPage{t: t, ctx: ctx}
	p.do(chromedp.EmulateViewport(width, height, viewport...), chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: recordErrors})
		return err
	}))
	t.Cleanup(func() {
		errs, err := chromedp.Run(p.ctx, chromedp.Evaluate[[]string](`window.jsErrors ?? []`))
		if err == nil && len(errs) > 0 {
			t.Errorf("errors on the page: %v", errs)
		}
	})
	return p
}

func (p browserPage) do(actions ...chromedp.Action[chromedp.Void]) {
	p.t.Helper()
	if err := chromedp.Do(p.ctx, actions...); err != nil {
		p.t.Fatal(err)
	}
}

// eval evaluates js, awaiting it when it is a promise, into a T.
func eval[T any](p browserPage, js string) T {
	p.t.Helper()
	v, err := chromedp.Run(p.ctx, chromedp.Evaluate[T](js, chromedp.EvalAwaitPromise))
	if err != nil {
		p.t.Fatalf("%s: %v", js, err)
	}
	return v
}

// run runs a script for its effect.
func (p browserPage) run(js string) {
	p.t.Helper()
	eval[any](p, js+"; null")
}

// text is the visible text of the first element matching selector, empty when none does.
func (p browserPage) text(selector string) string {
	p.t.Helper()
	return eval[string](p, fmt.Sprintf(`document.querySelector(%q)?.innerText ?? ""`, selector))
}

// waitFor polls a JavaScript condition, which may be a promise, until it holds. An error, such as a navigation leaving
// no page to ask for a moment, is tried again.
func (p browserPage) waitFor(condition string) {
	p.t.Helper()
	p.waitWithin(waitTimeout, condition)
}

func (p browserPage) waitWithin(limit time.Duration, condition string) {
	p.t.Helper()
	var err error
	for deadline := time.Now().Add(limit); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		var holds bool
		if holds, err = chromedp.Run(p.ctx, chromedp.Evaluate[bool](condition, chromedp.EvalAwaitPromise)); err == nil && holds {
			return
		}
	}
	body, _ := chromedp.Run(p.ctx, chromedp.Evaluate[string](`document.body?.innerText ?? ""`))
	p.t.Fatalf("still not true after %s: %s (%v)\npage: %s", limit, condition, err, body)
}

// click clicks like a finger. A render may replace the element between finding it and clicking it; the click is
// then tried again on the new element.
func (p browserPage) click(selector string) {
	p.t.Helper()
	var err error
	for range 5 {
		if err = chromedp.Do(p.ctx, chromedp.Click(chromedp.CSS(selector))); err == nil || !strings.Contains(err.Error(), "node") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		p.t.Fatalf("click %s: %v", selector, err)
	}
}

// typeInto replaces the field's value by typing text, as a person would.
func (p browserPage) typeInto(selector, text string) {
	p.t.Helper()
	p.do(chromedp.SetValue(chromedp.CSS(selector), ""), chromedp.SendKeys(chromedp.CSS(selector), text))
}

// screenshot saves the viewport as a PNG, for looking at a page while writing a test.
func (p browserPage) screenshot(path string) {
	p.t.Helper()
	png, err := chromedp.Run(p.ctx, chromedp.CaptureScreenshot())
	if err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, png, 0o600); err != nil {
		p.t.Fatal(err)
	}
}
