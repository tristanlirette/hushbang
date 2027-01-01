// update-bangs downloads DuckDuckGo's bang list and writes the part Hushbang
// uses, name and target URL, to the file it is given.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	source = "https://duckduckgo.com/bang.js"
	// Some targets are relative to DuckDuckGo itself ("/?q={{{s}}}+filetype:pdf").
	base = "https://duckduckgo.com"
	// The list held 13,601 bangs in December 2026. One far shorter is a
	// truncated download or a new format, not an update.
	minBangs = 10000
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("update-bangs: ")
	if len(os.Args) != 2 {
		log.Fatal("usage: update-bangs <bangs.json>")
	}
	if err := update(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func update(file string) error {
	src, err := download()
	if err != nil {
		return err
	}
	list, skipped, err := parse(src)
	if err != nil {
		return err
	}
	for _, s := range skipped {
		log.Printf("skipped %s", s)
	}
	if err := check(list); err != nil {
		return err
	}

	old := map[string]string{}
	switch data, err := os.ReadFile(file); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &old); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	added, removed, changed := diff(old, list)
	log.Printf("%d bangs: %d added, %d removed, %d changed", len(list), added, removed, changed)

	out, err := encode(list)
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o644)
}

func download() ([]byte, error) {
	client := &http.Client{Timeout: time.Minute}
	res, err := client.Get(source)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", source, res.Status)
	}
	return io.ReadAll(res.Body)
}

// parse reads bang.js, which is plain JSON, into name → target URL. Names are
// lowercased and URLs made absolute and ASCII. Entries that aren't http(s) are
// left out and described in skipped.
func parse(src []byte) (list map[string]string, skipped []string, err error) {
	var entries []struct {
		Name string `json:"t"`
		URL  string `json:"u"`
	}
	if err := json.Unmarshal(src, &entries); err != nil {
		return nil, nil, fmt.Errorf("bang.js: %w", err)
	}
	list = make(map[string]string, len(entries))
	for _, e := range entries {
		name := strings.ToLower(e.Name)
		target := strings.TrimSpace(e.URL)
		if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") {
			target = base + target
		}
		if !strings.HasPrefix(target, "https://") && !strings.HasPrefix(target, "http://") {
			skipped = append(skipped, fmt.Sprintf("!%s: %q", e.Name, e.URL))
			continue
		}
		if _, dup := list[name]; dup {
			return nil, nil, fmt.Errorf("bang.js: two bangs named !%s", name)
		}
		list[name] = escape(target)
	}
	return list, skipped, nil
}

// escape percent-encodes what can't stand in a Location header or breaks a
// URL (spaces, quotes, control characters, non-ASCII) and leaves the rest,
// existing escapes and the placeholder's braces included.
func escape(target string) string {
	var sb strings.Builder
	for i := range len(target) {
		if c := target[i]; c <= ' ' || c >= 0x7f || c == '"' {
			fmt.Fprintf(&sb, "%%%02X", c)
		} else {
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

func check(list map[string]string) error {
	if len(list) < minBangs {
		return fmt.Errorf("only %d bangs, expected at least %d", len(list), minBangs)
	}
	if list["w"] == "" {
		return errors.New("no !w in the list")
	}
	return nil
}

// encode writes one bang per line, sorted, so that a git diff of the file
// shows which bangs changed.
func encode(list map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(list)
	return buf.Bytes(), err
}

func diff(old, new map[string]string) (added, removed, changed int) {
	for name, target := range new {
		if was, ok := old[name]; !ok {
			added++
		} else if was != target {
			changed++
		}
	}
	for name := range old {
		if _, ok := new[name]; !ok {
			removed++
		}
	}
	return
}
