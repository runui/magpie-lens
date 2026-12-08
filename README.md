# Magpie Usage Proxy

This standalone Go program serves an anonymous, read-only Usage overview at
`/?view=usage`. It fetches the native page and its static assets from the running
Magpie instance. Reload the browser after updating Magpie to get its current
Overview. The proxy requires Go 1.22 or newer.

| Environment variable | Value |
| --- | --- |
| `MAGPIE_UPSTREAM_URL` | Address of the authenticated `magpie web` instance, such as `http://127.0.0.1:3430`. |
| `MAGPIE_WEB_KEY` | The instance's web sign-in key, also the `k` value in the link Magpie prints. |
| `LISTEN_ADDR` | Proxy address. Default `127.0.0.1:8080`. Use `0.0.0.0:8080` to listen on every IPv4 interface. |
| `USAGE_PROXY_QUOTAS` | Set to `1` to also forward the ordinary allowance and allowance history reads. |
| `USAGE_ENHANCEMENT_JS` | Optional path to a local JavaScript module that exports CSS as its default value. |

From this directory, with `MAGPIE_WEB_KEY` already exported, run:

```sh
MAGPIE_UPSTREAM_URL=http://127.0.0.1:3430 LISTEN_ADDR=127.0.0.1:8080 go run .
```

Open `http://127.0.0.1:8080/?view=usage`. The proxy adds `tab=usage` to select
Overview even if the browser previously saved the Requests tab. The native
range picker and Refresh button read fresh data from Magpie. Set a fixed
`MAGPIE_WEB_KEY` on the upstream to keep the same sign-in key across restarts.

The proxy allows `GET` and `HEAD` for the Overview, its static assets and
`/api/usage`. It passes successful usage responses through byte for byte.
The native page displays Gateway key labels and consumption, along with
the Agent, Model, Account and Provider data Magpie has recorded. The entire
summary is available anonymously, including any original labels, session
summaries and usage-log path in the upstream response.

With `USAGE_PROXY_QUOTAS=1`, the allowlist also forwards
`/api/usage/quotas` and `/api/usage/quotas/history` for balances, subscription
windows and trends. These responses may include account names and upstream
status messages. Forced provider refresh parameters are dropped. The proxy
keeps the sign-in cookie server-side and uses small local responses for the
native shell's startup. Management APIs, request details and writes are blocked.

When `USAGE_ENHANCEMENT_JS` is set, the optional module runs in a Web Worker
after the native page loads. For example, a file can contain:

```js
export default "#view-usage { font-variant-numeric: tabular-nums; }";
```

Only a CSS string returned by the module is applied to the document. If the
file is absent, fails to load or evaluate, or the worker times out, the
Overview remains available. The file is read when the proxy starts.

Run `go build .` to produce a standalone executable or `go test -race ./...`
to verify the proxy.
