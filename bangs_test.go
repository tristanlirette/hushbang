package main

import "testing"

// Templates as they appear in bangs.json, trimmed to the shapes that matter.
var testBangs = bangs{
	list: map[string]string{
		"w":       "https://en.wikipedia.org/wiki/Special:Search?search={{{s}}}",
		"gh":      "https://github.com/search?utf8=%E2%9C%93&q={{{s}}}",
		"c++":     "http://www.cplusplus.com/search.do?q={{{s}}}",
		"d":       "https://www.thefreedictionary.com/{{{s}}}",
		"abcya":   "https://www.abcya.com/search/?term={{{s}}}&type={{{s}}}",
		"rtfd":    "http://{{{s}}}.rtfd.io",
		"wayback": "https://web.archive.org/web/*/{{{s}}}",
		"pdf":     "https://duckduckgo.com/?q={{{s}}}+filetype:pdf",
		"nbang":   "https://duckduckgo.com/newbang",
	},
	fallback: "https://duckduckgo.com/?q={{{s}}}",
}

func TestResolve(t *testing.T) {
	const wiki = "https://en.wikipedia.org/wiki/Special:Search?search="
	const ddg = "https://duckduckgo.com/?q="
	for _, tc := range []struct{ name, query, want string }{
		{"bang first", "!w United Nations", wiki + "United%20Nations"},
		{"bang last", "United Nations !w", wiki + "United%20Nations"},
		{"bang in the middle", "United !w Nations", wiki + "United%20Nations"},
		{"case-insensitive bang", "!W Foo", wiki + "Foo"},
		{"runs of whitespace collapse", "  !w  a \t b ", wiki + "a%20b"},
		{"first known bang wins", "!w !gh foo", wiki + "%21gh%20foo"},
		{"unknown bang before a known one stays in the search", "!nosuch !w foo", wiki + "%21nosuch%20foo"},
		{"punctuation in the bang", "!c++ foo", "http://www.cplusplus.com/search.do?q=foo"},
		{"reserved characters", "!gh a/b c+d&e", "https://github.com/search?utf8=%E2%9C%93&q=a%2Fb%20c%2Bd%26e"},
		{"slash in a path", "!d a/b", "https://www.thefreedictionary.com/a%2Fb"},
		{"non-ASCII", "!w Zürich", wiki + "Z%C3%BCrich"},
		{"every placeholder is filled", "!abcya x y", "https://www.abcya.com/search/?term=x%20y&type=x%20y"},
		{"a search that looks like the placeholder", "!abcya {{{s}}}", "https://www.abcya.com/search/?term=%7B%7B%7Bs%7D%7D%7D&type=%7B%7B%7Bs%7D%7D%7D"},
		{"placeholder in the hostname", "!rtfd evil.com/", "http://evil.com%2F.rtfd.io"},
		{"no placeholder", "!nbang foo", "https://duckduckgo.com/newbang"},
		{"line breaks separate words, never reach the URL", "!w a\r\nSet-Cookie: x", wiki + "a%20Set-Cookie%3A%20x"},
		{"wayback keeps the address readable", "!wayback https://example.com/x?y=1&z=2#f", "https://web.archive.org/web/*/https://example.com/x?y=1&z=2%23f"},

		{"bang alone goes home", "!w", "https://en.wikipedia.org"},
		{"bang alone, hostname placeholder", "!rtfd", "http://rtfd.io"},
		{"bang alone, DuckDuckGo-relative", "!pdf", "https://duckduckgo.com"},
		{"bang alone, no placeholder", "!nbang", "https://duckduckgo.com/newbang"},

		{"no bang", "weather paris", ddg + "weather%20paris"},
		{"unknown bang", "!nosuch foo", ddg + "%21nosuch%20foo"},
		{"lone exclamation mark", "! foo", ddg + "%21%20foo"},
		{"a bang needs its leading mark", "w foo", ddg + "w%20foo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := testBangs.resolve(tc.query); got != tc.want {
				t.Errorf("resolve(%q)\n got %s\nwant %s", tc.query, got, tc.want)
			}
		})
	}
}

func TestEmbeddedList(t *testing.T) {
	b, err := loadBangs("https://duckduckgo.com/?q={{{s}}}")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.list) < 10000 {
		t.Errorf("only %d bangs", len(b.list))
	}
	want := "https://en.wikipedia.org/wiki/Special:Search?search=United%20Nations"
	if got := b.resolve("!w United Nations"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
