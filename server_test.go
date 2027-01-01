package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(t *testing.T, method, target string) *http.Response {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandler(testBangs).ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec.Result()
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRedirect(t *testing.T) {
	for _, method := range []string{"GET", "HEAD"} {
		res := request(t, method, "/?q=%21w+United+Nations")
		if res.StatusCode != http.StatusFound {
			t.Errorf("%s: status %d", method, res.StatusCode)
		}
		want := "https://en.wikipedia.org/wiki/Special:Search?search=United%20Nations"
		if got := res.Header.Get("Location"); got != want {
			t.Errorf("%s: Location %s, want %s", method, got, want)
		}
	}
}

func TestPageWithoutQuery(t *testing.T) {
	for _, target := range []string{"/", "/?q=", "/?q=+++"} {
		res := request(t, "GET", target)
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", target, res.StatusCode)
		}
		if ct := res.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", target, ct)
		}
		if !strings.Contains(body(t, res), `name="q"`) {
			t.Errorf("%s: no search field", target)
		}
	}
}

func TestAPI(t *testing.T) {
	for _, tc := range []struct {
		target string
		status int
		want   map[string]string
	}{
		{"/api/resolve?q=%21gh+a%26b", 200, map[string]string{"url": "https://github.com/search?utf8=%E2%9C%93&q=a%26b"}},
		{"/api/resolve?q=foo", 200, map[string]string{"url": "https://duckduckgo.com/?q=foo"}},
		{"/api/resolve", 400, map[string]string{"error": "missing q"}},
		{"/api/resolve?q=+", 400, map[string]string{"error": "missing q"}},
	} {
		res := request(t, "GET", tc.target)
		if res.StatusCode != tc.status {
			t.Errorf("%s: status %d, want %d", tc.target, res.StatusCode, tc.status)
		}
		if ct := res.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s: Content-Type %q", tc.target, ct)
		}
		raw := body(t, res)
		var got map[string]string
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			t.Fatalf("%s: %v in %q", tc.target, err, raw)
		}
		if len(got) != 1 {
			t.Errorf("%s: %v", tc.target, got)
		}
		for k, v := range tc.want {
			if got[k] != v {
				t.Errorf("%s: %s = %q, want %q", tc.target, k, got[k], v)
			}
		}
		// Readable by a person and by naive clients: no & escapes.
		if strings.Contains(raw, `\u0026`) {
			t.Errorf("%s: escaped ampersand in %s", tc.target, raw)
		}
	}
}

func TestReferrerPolicyOnEveryResponse(t *testing.T) {
	for target, status := range map[string]int{
		"/":                     200,
		"/?q=%21w+foo":          302,
		"/?q=foo":               302,
		"/api/resolve?q=%21w+a": 200,
		"/api/resolve":          400,
		"/nosuchpage":           404,
	} {
		res := request(t, "GET", target)
		if res.StatusCode != status {
			t.Errorf("%s: status %d, want %d", target, res.StatusCode, status)
		}
		if got := res.Header.Values("Referrer-Policy"); len(got) != 1 || got[0] != "same-origin" {
			t.Errorf("%s: Referrer-Policy %q", target, got)
		}
	}
	res := request(t, "POST", "/?q=foo")
	if res.StatusCode != http.StatusMethodNotAllowed || res.Header.Get("Referrer-Policy") != "same-origin" {
		t.Errorf("POST: status %d, Referrer-Policy %q", res.StatusCode, res.Header.Get("Referrer-Policy"))
	}
}
