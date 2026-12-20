package apptest

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"
)

// FakeNgrok is ngrok's edge as a phone's browser meets it, in front of the app: a GET without the
// ngrok-skip-browser-warning header or the cookie of a click through gets the warning page (HTTP 200, text/html,
// ngrok-error-code ERR_NGROK_6024); while the app is stopped or cannot be reached, everything gets the error page
// (HTTP 404, ngrok-error-code ERR_NGROK_3200). Neither carries the app header. The rest goes to the app.
type FakeNgrok struct {
	URL string

	mu               sync.Mutex
	appStopped       bool
	laptopClockAhead time.Duration
	requests         map[string]int
}

// NgrokWarningCookie is set by the warning page's Visit Site button, as ngrok's own page does.
const NgrokWarningCookie = "abuse_interstitial"

func NewFakeNgrok(t *testing.T, appURL string) *FakeNgrok {
	t.Helper()
	target, err := url.Parse(appURL)
	if err != nil {
		t.Fatal(err)
	}
	n := &FakeNgrok{requests: map[string]int{}}
	proxy := &httputil.ReverseProxy{
		Rewrite:        func(r *httputil.ProxyRequest) { r.SetURL(target) },
		ModifyResponse: n.shiftLaptopTime,
		ErrorHandler:   func(w http.ResponseWriter, _ *http.Request, _ error) { ngrokErrorPage(w) },
	}
	edge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		stopped := n.appStopped
		n.mu.Unlock()
		if stopped {
			ngrokErrorPage(w)
			return
		}
		if r.Method == http.MethodGet && r.Header.Get("ngrok-skip-browser-warning") == "" && !clickedThrough(r) {
			ngrokWarningPage(w)
			return
		}
		n.mu.Lock()
		n.requests[r.URL.Path]++
		n.mu.Unlock()
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(edge.Close)
	n.URL = edge.URL
	return n
}

// SetAppStopped makes the edge answer as if the app were stopped, whether it runs or not.
func (n *FakeNgrok) SetAppStopped(stopped bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.appStopped = stopped
}

// SetLaptopClockAhead shifts the laptop_time of the app's JSON replies, as a laptop clock that is off would.
func (n *FakeNgrok) SetLaptopClockAhead(ahead time.Duration) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.laptopClockAhead = ahead
}

// Requests is the number of requests for the path that reached the app.
func (n *FakeNgrok) Requests(path string) int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.requests[path]
}

func clickedThrough(r *http.Request) bool {
	_, err := r.Cookie(NgrokWarningCookie)
	return err == nil
}

func ngrokWarningPage(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("ngrok-error-code", "ERR_NGROK_6024")
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, `<!doctype html><title>ngrok</title><h1>You are about to visit this site</h1>
<button id="ngrok-visit" onclick="document.cookie='`+NgrokWarningCookie+`=1; path=/'; location.reload()">Visit Site</button>`)
}

func ngrokErrorPage(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("ngrok-error-code", "ERR_NGROK_3200")
	w.WriteHeader(http.StatusNotFound)
	io.WriteString(w, `<!doctype html><title>ngrok</title><h1>The endpoint is offline.</h1>`)
}

var laptopTimeField = regexp.MustCompile(`"laptop_time":"([^"]+)"`)

func (n *FakeNgrok) shiftLaptopTime(res *http.Response) error {
	n.mu.Lock()
	ahead := n.laptopClockAhead
	n.mu.Unlock()
	if ahead == 0 {
		return nil
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return err
	}
	body = laptopTimeField.ReplaceAllFunc(body, func(field []byte) []byte {
		at, err := time.Parse(time.RFC3339Nano, string(laptopTimeField.FindSubmatch(field)[1]))
		if err != nil {
			return field
		}
		return []byte(`"laptop_time":"` + at.Add(ahead).UTC().Format("2006-01-02T15:04:05.000Z07:00") + `"`)
	})
	res.Body = io.NopCloser(bytes.NewReader(body))
	res.ContentLength = int64(len(body))
	res.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}
