<div align="center">

<img src="assets/icon-256.png" width="96" alt="Magpie Lens">

# Magpie Lens

**Usage in focus. Keys out of frame.**

A read-only, no-sign-in view of your magpie Usage page.<br>
Share the link or put it on a wall display: viewers see the numbers, and can't change a thing.

[English](README.md) · [简体中文](README.zh-CN.md)

</div>

<br>

Magpie Lens is an independent, open-source companion to [magpie](https://github.com/yetone/magpie). magpie's Usage page is the best place to see what you've spent, but it sits behind the same web sign-in as every setting, provider and key. Sharing it usually means sharing the control panel.

Magpie Lens splits the Usage view out into a separate, read-only page. The numbers stay; the keys and controls don't. It is one small Go binary next to magpie, and viewers need only a browser.

| | magpie web | Magpie Lens |
| :-- | :-- | :-- |
| For | you, the administrator | teammates, family and visitors (or a wall display) |
| Sign-in | the web sign-in key | none |
| Scope | the whole app | the Usage overview |
| Writes | yes | no |
| Where the key lives | the browser session | only in the lens process |

> **"No sign-in" is not "no names".** Viewers don't log in, but the page can still show labels and names magpie recorded. Check the page before you share it.

## Is it for you?

Magpie Lens is a good fit if you want to:

- put usage on a team dashboard, a TV or a stream overlay;
- show spend, balances and trends to people who don't use magpie, without giving them a login;
- keep the Usage overview public and everything else private.

It is not for you if you need:

- per-person accounts or an audit trail (put an identity-aware proxy in front);
- request-level details, CSV export, sessions or context (use magpie itself);
- a hardened public service with TLS and login built in (it has neither);
- a redacted report (it forwards magpie's summary as it is).

## Quick start

You need Go 1.22 or newer, a running `magpie web`, and its web sign-in key — the `k` value in the link magpie prints.

From this directory:

```sh
MAGPIE_UPSTREAM_URL=http://127.0.0.1:3430 \
MAGPIE_WEB_KEY='the k value' \
go run .
```

Open <http://127.0.0.1:8093>. The default listen address is `127.0.0.1:8093`; set `LISTEN_ADDR` to change it.

To build a standalone binary:

```sh
go build -o magpie-lens .
./magpie-lens
```

Magpie Lens signs in to `magpie web` once at startup and keeps the cookie. If magpie's key changes, restart the lens with the new key. Set a fixed `MAGPIE_WEB_KEY` on the upstream to keep the same sign-in key across restarts.

The key is a secret. If you don't want it in your shell history, export it first: `read -rs MAGPIE_WEB_KEY; export MAGPIE_WEB_KEY`.

### Run with Docker

Export `MAGPIE_WEB_KEY` as above and use an upstream URL the container can reach. If the package is private, sign in to `ghcr.io` with credentials that have package read access.

```sh
docker run --rm -p 127.0.0.1:8093:8093 \
  -e MAGPIE_UPSTREAM_URL=https://magpie.example.com \
  -e MAGPIE_WEB_KEY \
  ghcr.io/runui/magpie-lens:latest
```

Open <http://127.0.0.1:8093>. Pushes to `main` publish Linux images for `amd64` and `arm64` with the tags `latest` and `sha-<full commit SHA>`.

## What the lens shows

The Usage overview includes these figures and controls.

- the range picker and Refresh;
- total spend and the token, cost, cache and call tiles;
- the usage chart;
- rankings for Agents, Models, Accounts and Gateway keys;
- Allowances, including balances, subscription windows and trends, enabled by default.

Viewers can change the range, refresh the overview, sort and expand lists, switch between allowance cards and the table, and explore trends.

The numbers are magpie's. How they are counted, and where balances come from, are explained in magpie's [Usage](https://usemagpie.ai/docs/usage) and [Quota](https://usemagpie.ai/docs/quota) guides.

## What stays out of frame

Magpie Lens allows `GET` and `HEAD` only. Everything below is refused:

- settings, providers, gateway keys and account management;
- Requests, Sessions and Context — the other Usage tabs;
- CSV export, request content and the usage-log contents;
- check-ins, provider refresh and **Clear usage**;
- every write and every management API.

Anything outside the allowlist gets a local `404` or `405` and never reaches magpie. Magpie Lens embeds its read-only JavaScript and stylesheet in the binary and injects both automatically. They disable management controls, their context menus and links out of the overview.

## Sharing safely

The link is the only lock. The default `127.0.0.1:8093` is reachable only from this machine. Before you change that, decide who should see the page.

- **On your local network:** set `LISTEN_ADDR=0.0.0.0:8093` and allow the port through the firewall. Anyone who can reach the address can see the page.
- **On the internet:** keep the lens on loopback and put a reverse proxy in front for TLS and authentication. Serve it at the root of a host — a subdomain is simplest. A subpath needs code changes because the injected `/_usage/…` paths are root-absolute.
- **For a few people:** a private network such as Tailscale or WireGuard is often simpler and safer than a public login.

Magpie Lens has no built-in user accounts, TLS or rate limiting.

### What the response can contain

Magpie Lens forwards magpie's Usage summary as it is. It does not decide which fields are sensitive:

- Gateway key labels, account names, and agent, model and provider names;
- session summaries and the usage-log path, even when the page does not draw them;
- when allowances are enabled, balances, subscription windows, account names and upstream status messages.

The response is at `/api/usage`; open it to see exactly what a viewer can read.

| Key | What it is | In the lens? |
| :-- | :-- | :-- |
| web sign-in key | logs you into `magpie web` | never |
| Gateway key | a client's key for magpie's gateway | its label, not its secret |
| provider API key | your credential with a vendor | never the raw key; a saved name may appear |

Raw credentials are not part of the Usage response. The web sign-in key stays on the lens process; Gateway key secrets and provider API keys are not served. But names and labels are.

The **Hide accounts** button affects the current browser's display only. Account names can still be present in the API responses.

The optional appearance file is served to viewers as JavaScript. Do not put secrets in it.

### Before you share

- [ ] Open the link you plan to share in a private window.
- [ ] Check the range, the timezone and whether Allowances are shown.
- [ ] Look for Gateway key, account, model and provider names you don't want public.
- [ ] Set `USAGE_PROXY_QUOTAS=0` if you want to exclude allowances from the shared page.
- [ ] If the page leaves this machine, put TLS and authentication in front.
- [ ] After updating magpie, check that no controls reappeared.

A minimal nginx front (TLS certificate directives omitted):

```nginx
server {
    listen 443 ssl;
    server_name usage.example.com;

    auth_basic "Magpie Lens";
    auth_basic_user_file /etc/nginx/.htpasswd;

    location / {
        proxy_pass http://127.0.0.1:8093;
    }
}
```

## Focus the lens

### Ranges and time zones

The page has its own range picker and remembers the viewer's last fixed choice. A `period` in the page URL overrides it at load for the fixed choices: `today`, `last:24h` (or any `last:Nh`, 1–720), `7d`, `30d` and `all`. A custom date range in the page URL is accepted by the proxy but the page ignores it; pick a custom range in the page, or use `/api/usage`.

The JSON endpoint `/api/usage` also takes a `period` and a `tz`. The page sends the viewer's browser time zone; there is no page URL parameter for a different zone.

| Query | Meaning |
| :-- | :-- |
| `period=today` | from local midnight |
| `period=7d`, `period=30d` | the last 7 or 30 days, from local midnight |
| `period=all` | everything magpie has recorded |
| `period=last:24h` | a window ending now; 1–720 hours |
| `period=2026-11-01..2026-11-30` | a date range; `/api/usage` or the page's picker |
| `period=2026-11-01T09:00..2026-11-02T18:00` | a time range; `/api/usage` only |
| `tz=Asia%2FShanghai` | an IANA time zone, URL-encoded; `/api/usage` only |

```text
http://127.0.0.1:8093/?view=usage&tab=usage&period=7d
http://127.0.0.1:8093/?view=usage&tab=usage&period=last:24h
http://127.0.0.1:8093/api/usage?period=2026-11-01..2026-11-30&tz=Asia%2FShanghai
```

The page uses the viewer's browser time zone; if the browser reports none, magpie uses its own. The page only answers `view=usage`; opening `/` redirects to `/?view=usage`, and a missing `tab=usage` is added. The page strips `period` from the address bar after it reads it, so keep the original link if you want to share that range.

### Change how it looks

Set `USAGE_ENHANCEMENT_JS` to a local JavaScript module whose default export is a CSS string:

```js
// theme.js
export default `
  #view-usage { font-variant-numeric: tabular-nums; }
  #usageCost { font-size: 1.4rem; }
`;
```

```sh
USAGE_ENHANCEMENT_JS=./examples/theme.js \
MAGPIE_UPSTREAM_URL=http://127.0.0.1:3430 \
MAGPIE_WEB_KEY='the k value' \
go run .
```

A sample is in [`examples/theme.js`](examples/theme.js).

The file is read at startup; restart after editing it. It runs in a Web Worker after the page loads, only the returned CSS string is applied, and a missing, broken or slow module leaves the original page in place. The file and its returned CSS are limited to 128 KiB; the worker has three seconds.

The file is public: it is served to the browser as `/_usage/appearance.js`. Treat it as code you are publishing.

## When it doesn't work

| What you see | What to do |
| :-- | :-- |
| `MAGPIE_UPSTREAM_URL must be an http(s) URL without credentials, query or fragment` | Use the base URL of `magpie web`, for example `http://127.0.0.1:3430`. |
| `MAGPIE_WEB_KEY must be a Magpie web sign-in key` | Copy the `k` value from the link magpie prints. It must be at least 16 characters. |
| `Could not reach Magpie web for sign-in` | Is `magpie web` running and reachable? If it is HTTPS, its certificate must be trusted. The lens does not use `HTTP_PROXY`/`HTTPS_PROXY` for its upstream connection. |
| `Magpie web sign-in returned HTTP 401` (or another code) | The key is wrong or has changed. Restart the lens with the current key. |
| `Magpie web did not return its sign-in cookie` | The URL probably points at something other than `magpie web`. |
| The page says `Magpie Usage is unavailable` (502) | The upstream returned an error or something that wasn't the expected HTML/JSON. Check that `magpie web` is healthy and that the key still works; restart the lens after a key change or an expired sign-in. |
| Allowances are empty | Check that `USAGE_PROXY_QUOTAS` is unset or `1`, and that the upstream Usage overview has allowance data. |
| The appearance is unchanged | Check the startup log for `Usage appearance script skipped`, the file path, the default export and the 128 KiB limit; restart after editing. |
| Another device can't open it | The default listens on `127.0.0.1` only. Set `LISTEN_ADDR=0.0.0.0:8093` and allow the port. |
| `address already in use` | Another process has the port. Change `LISTEN_ADDR`. |
| Management controls reappear after a magpie update | Update Magpie Lens to match the upstream Usage page. |

## How it works

```text
viewer's browser ──GET/HEAD──▶ Magpie Lens ──allowlisted reads──▶ magpie web
                               holds the web key
```

At startup, Magpie Lens signs in to `magpie web` and keeps the sign-in cookie. Each viewer request is served by the lens. The sign-in cookie stays in the lens; visitor cookies, authorization headers and forwarding headers are not sent upstream. magpie sees the lens's requests, not each viewer's.

The key is not written to responses, and the lens does not print it in its errors.

### Settings

| Variable | Default | What it does |
| :-- | :-- | :-- |
| `MAGPIE_UPSTREAM_URL` | — (required) | Base URL of the authenticated `magpie web`, such as `http://127.0.0.1:3430`. |
| `MAGPIE_WEB_KEY` | — (required) | The web sign-in key, the `k` value in the link magpie prints. |
| `LISTEN_ADDR` | `127.0.0.1:8093` | The address the lens listens on. Use `0.0.0.0:8093` for the local network. |
| `USAGE_PROXY_QUOTAS` | `1` | Forwards ordinary allowance and allowance history reads. Set to `0` to disable both. |
| `USAGE_ENHANCEMENT_JS` | unset | Path to a local JavaScript module that default-exports CSS. |

The `USAGE_PROXY_*` and `USAGE_*` names and the Go module name are kept from the tool's earlier working name; they are unchanged in this release.

### What it serves

| Path | What happens |
| :-- | :-- |
| `/` | magpie's Usage page with the built-in read-only script and stylesheet and, if configured, the appearance loader |
| `/api/usage` | the Usage summary, passed through |
| `/api/state` | a local empty shell state, so the page can start without exposing settings |
| `/boot.js` | a local boot stub with the current asset version |
| `/api/usage/quotas`, `/api/usage/quotas/history` | forwarded when `USAGE_PROXY_QUOTAS` is unset or `1`, with forced refresh parameters dropped. Otherwise returns `[]`. |
| `/api/usage/checkins/off` | a local `[]` |
| `/_usage/readonly.css`, `/_usage/readonly.js` | the lens's embedded read-only stylesheet and script |
| `/_usage/appearance.js`, `/_usage/appearance-*.js` | optional appearance scripts |
| static assets | only the files the Usage page needs: root-level assets, `plugins/`, `icons/`, `fonts/` |
| everything else | `404`; non-`GET`/`HEAD` methods get `405` |

Each route forwards only the query parameters it allows; anything else is rejected or dropped. The lens does not follow upstream redirects, turns unexpected upstream responses into a generic `502`, and sets `Cache-Control: no-store` on every response.

### Limits

- Go 1.22 or newer.
- Upstream requests time out after 12 seconds; the server allows 5 seconds for headers, 10 for reads, 20 for writes and 60 idle.
- The Usage page response is capped at 4 MiB; the appearance module at 128 KiB.
- The proxy's `period` accepts `last:1h` through `last:720h`, or a custom range of less than 11 years.

## Development

```sh
go build -o magpie-lens .
go test -race ./...
```

Magpie Lens is a standalone Go program. The Usage page and its assets come from the magpie instance it proxies; after upgrading magpie, check the page for controls that reappeared.

## License

[MIT](LICENSE)
