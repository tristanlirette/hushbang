# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Hushbang is a self-hosted `!bang` redirector in Go, standard library only. README.md is the spec of its behaviour: keep the two in step.

## Commands

```bash
nix develop -c go test ./...    # unit tests, no network
nix flake check                 # the same, plus a VM test of the NixOS module
nix run .#update-bangs          # refresh bangs.json from DuckDuckGo and commit it
```

The flake builds from `lib.fileset`s, and only sees files tracked by git: a new non-Go file needs adding to `files` in `flake.nix`.

## Layout

- `bangs.go`: the embedded list and `resolve`, the whole query → URL logic (pure).
- `server.go`: the two routes and `Referrer-Policy`, set outside the mux so that errors carry it too.
- `index.html`: the page. No JavaScript, no external resource.
- `cmd/update-bangs/`: turns DuckDuckGo's `bang.js` into `bangs.json`. All cleaning of the data happens there; the service trusts the file. Never edit `bangs.json` by hand.
- `nix/module.nix`, `nix/vm-test.nix`: `services.hushbang` and its test.

## Traps

- When unsure how a query should resolve, ask DuckDuckGo: `https://api.duckduckgo.com/?format=json&no_redirect=1&q=…`, field `Redirect`. Its targets can be newer than those in `bang.js` (`!w` gets `&go=Go`).
- Don't add a CSP with `form-action`: Chromium applies it to the redirect that follows the form, which would block every search.
- No CORS headers, on purpose: a public web page mustn't be able to find or query this service from a LAN browser.
