package main

import (
	"maps"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	const src = `[
		{"c":"Research","d":"en.wikipedia.org","r":9,"s":"Wikipedia","sc":"Reference","t":"w","u":"https://en.wikipedia.org/wiki/Special:Search?search={{{s}}}"},
		{"t":"aNOW","u":"https://primenow.amazon.com/search?k={{{s}}} "},
		{"t":"pdf","u":"/?q={{{s}}}+filetype:pdf"},
		{"t":"aapt","u":"http://www.aptoide.com/search/view?search_top= {{{s}}} &x=0"},
		{"t":"quote","u":"https://a.test/?p={\"text\":\"{{{s}}}\"}"},
		{"t":"uni","u":"https://a.test/é/{{{s}}}"},
		{"t":"pct","u":"https://a.test/?utf8=%E2%9C%93&q={{{s}}}"},
		{"t":"նայ","u":"http://nayiri.com/search?query={{{s}}}"},
		{"t":"open","u":"http://www.yelp.com/search#start=0"},
		{"t":"js","u":"javascript:alert(1)"},
		{"t":"proto","u":"//evil.test/{{{s}}}"}
	]`
	got, skipped, err := parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"w":     "https://en.wikipedia.org/wiki/Special:Search?search={{{s}}}",
		"anow":  "https://primenow.amazon.com/search?k={{{s}}}",
		"pdf":   "https://duckduckgo.com/?q={{{s}}}+filetype:pdf",
		"aapt":  "http://www.aptoide.com/search/view?search_top=%20{{{s}}}%20&x=0",
		"quote": "https://a.test/?p={%22text%22:%22{{{s}}}%22}",
		"uni":   "https://a.test/%C3%A9/{{{s}}}",
		"pct":   "https://a.test/?utf8=%E2%9C%93&q={{{s}}}",
		"նայ":   "http://nayiri.com/search?query={{{s}}}",
		"open":  "http://www.yelp.com/search#start=0",
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if len(skipped) != 2 || !strings.Contains(skipped[0], "js") || !strings.Contains(skipped[1], "proto") {
		t.Errorf("skipped %q", skipped)
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, _, err := parse([]byte("<html>blocked</html>")); err == nil {
		t.Error("no error for a page that isn't JSON")
	}
}

func TestParseRejectsNamesThatCollide(t *testing.T) {
	src := `[{"t":"A","u":"https://a.test/"},{"t":"a","u":"https://b.test/"}]`
	if _, _, err := parse([]byte(src)); err == nil {
		t.Error("no error for two bangs with one name")
	}
}

func TestCheck(t *testing.T) {
	big := map[string]string{}
	for i := range minBangs {
		big[strings.Repeat("x", i%50)+string(rune('a'+i%26))+strings.Repeat("y", i/50)] = "https://a.test/"
	}
	for len(big) < minBangs {
		big["z"+strings.Repeat("z", len(big))] = "https://a.test/"
	}
	if check(big) == nil {
		t.Error("accepted a list without w")
	}
	big["w"] = "https://en.wikipedia.org/"
	if err := check(big); err != nil {
		t.Errorf("refused a good list: %v", err)
	}
	if check(map[string]string{"w": "https://en.wikipedia.org/"}) == nil {
		t.Error("accepted a truncated list")
	}
}

func TestEncodeIsSortedOnePerLine(t *testing.T) {
	got, err := encode(map[string]string{"w": "https://a.test/?a=1&q={{{s}}}", "a": "https://b.test/"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"a\": \"https://b.test/\",\n  \"w\": \"https://a.test/?a=1&q={{{s}}}\"\n}\n"
	if string(got) != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestDiff(t *testing.T) {
	added, removed, changed := diff(
		map[string]string{"a": "1", "b": "2", "c": "3"},
		map[string]string{"a": "1", "b": "9", "d": "4", "e": "5"},
	)
	if added != 2 || removed != 1 || changed != 1 {
		t.Errorf("added %d, removed %d, changed %d", added, removed, changed)
	}
}
