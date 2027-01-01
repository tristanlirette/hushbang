# Hushbang

DuckDuckGo's [!bangs](https://duckduckgo.com/bangs), self-hosted. `!w Pablo Picasso` redirects to Wikipedia, `!gh nixpkgs` to a GitHub search. The bangs are held in memory, and Hushbang itself never contacts another site.

This program has been entirely written by Claude Opus 5.6 with minimal developer review. Review the code and use it at your own risk.

## Use

- **The page**, `/`: type a query and press Enter.
- **Redirect**, `GET /?q=<query>`: a 302 to the target. To search from the address bar, add `https://<host>/?q=%s` as a search engine in your browser.
- **API**, `GET /api/resolve?q=<query>`: the target as JSON, without the redirect.

```console
$ curl 'https://bang.example.com/api/resolve?q=!w+Pablo+Picasso'
{"url":"https://en.wikipedia.org/wiki/Special:Search?search=Pablo%20Picasso"}
```

A missing or blank `q` gives the page on `/`, and a 400 with `{"error":"missing q"}` from the API.

That URL is Wikipedia's search, which then redirects to the article by itself. Hushbang returns the bang's target and doesn't follow it.

## How a query is read

- The first word that is a known bang picks the site, wherever it stands in the query. Upper or lower case doesn't matter.
- The other words are the search. An unknown `!word` stays in it.
- A bang alone, `!w`, goes to the site's home page.
- Without a known bang, the whole query goes to DuckDuckGo (`services.hushbang.fallbackUrl`).

Every response carries `Referrer-Policy: same-origin`, so the sites it redirects to don't learn where the visitor came from.

## Update the bangs

```bash
nix run .#update-bangs
```

This downloads https://duckduckgo.com/bang.js, rewrites `bangs.json` and commits that file. It doesn't push. The file has one bang per line, so `git show` lists what changed.

## Run and deploy

```bash
nix run . -- -listen 127.0.0.1:8092
```

As a flake input, on NixOS:

```nix
imports = [ hushbang.nixosModules.default ];
services.hushbang.enable = true; # port 8092; the firewall is up to you
```
