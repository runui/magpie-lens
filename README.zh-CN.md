<div align="center">

<img src="assets/icon-256.png" width="96" alt="Magpie Lens">

# Magpie Lens

**用量入镜，钥匙留在画外。**

一条只读、免登录的链接，打开就是你 magpie 的 Usage 概览。<br>
发给同事、放上大屏、留在屏幕上——他们只看得到数字，改不了任何东西。

[English](README.md) · 简体中文

</div>

<br>

Magpie Lens 是 [magpie](https://github.com/yetone/magpie/blob/main/README.zh-CN.md) 的独立开源配套工具。magpie 的 Usage 页是看花费最好的地方，但它和设置、Provider、密钥在同一个 web 登录后面。想分享用量，往往等于把整个控制台一起交出去。

Magpie Lens 把 Usage 单独拿出来，做成一条只读链接：数字留下，钥匙和控制都不出现。它是 magpie 旁边的一个小 Go 二进制；查看者只需要浏览器。

| | magpie web | Magpie Lens |
| :-- | :-- | :-- |
| 给谁用 | 你，管理员 | 同事、家人、访客，或一块大屏 |
| 登录 | web 登录 key | 不需要 |
| 范围 | 整个应用 | Usage 概览 |
| 写操作 | 有 | 没有 |
| key 在哪 | 浏览器会话 | 只在 Lens 进程里 |

> **「免登录」不等于「不显示名字」。** 查看者不用登录，但页面仍会显示 magpie 记录下来的标签和名称。分享前先自己看一遍。

## 适合你吗？

如果你想要这些，Magpie Lens 适合你：

- 把用量放到团队看板、电视或直播画面上；
- 给不用 magpie 的人看花费、余额和趋势，又不想给他们一个登录；
- 只公开 Usage 概览，其它都保持私有。

如果你需要这些，它不适合你：

- 每人一个账号或保留审计记录（在前面加一层身份认证代理）；
- 请求级明细、CSV 导出、会话或上下文（直接用 magpie）；
- 自带 TLS 和登录的公网服务（两样都没有）；
- 一份脱敏报告（它原样转发 magpie 的摘要）。

## 快速开始

你需要 Go 1.22 或更新版本、一个正在运行的 `magpie web`，以及它的 web 登录 key——也就是 magpie 打印的链接里的 `k` 值。

在这个目录里：

```sh
MAGPIE_UPSTREAM_URL=http://127.0.0.1:3430 \
MAGPIE_WEB_KEY='你的 k 值' \
go run .
```

打开 <http://127.0.0.1:8093>。默认只监听 `127.0.0.1:8093`；用 `LISTEN_ADDR` 可以改。

编译成独立可执行文件：

```sh
go build -o magpie-lens .
./magpie-lens
```

Magpie Lens 在启动时登录一次 `magpie web`，之后一直保留 cookie。magpie 的 key 变了，就用新 key 重启 Lens。想重启后链接不变，可以给上游设置固定的 `MAGPIE_WEB_KEY`。

key 是秘密。不想让它留在 shell 历史里，可以先运行 `read -rs MAGPIE_WEB_KEY; export MAGPIE_WEB_KEY` 再输入。

### 使用 Docker 运行

按照上文导出 `MAGPIE_WEB_KEY`，并将上游 URL 换成容器可以访问的 `magpie web` 地址。如果镜像包是私有的，请先用有读取权限的凭据登录 `ghcr.io`。

```sh
docker run --rm -p 127.0.0.1:8093:8093 \
  -e MAGPIE_UPSTREAM_URL=https://magpie.example.com \
  -e MAGPIE_WEB_KEY \
  ghcr.io/runui/magpie-lens:latest
```

打开 <http://127.0.0.1:8093>。推送到 `main` 后，工作流会发布支持 Linux `amd64` 和 `arm64` 的镜像，标签为 `latest` 和 `sha-<完整提交 SHA>`。

## 镜头里有什么

Usage 概览提供这些数据和查看工具。

- 时间范围选择和 Refresh；
- 总花费，以及 token、花费、缓存和调用数卡片；
- 用量趋势图；
- Agents、Models、Accounts 和 Gateway keys 排行；
- 默认展示 Allowances，包括余额、订阅窗口和额度趋势。

查看者可以切换日期范围、刷新概览、排序和展开列表、切换额度卡片或表格，以及查看趋势。

数字都是 magpie 的。统计口径和余额来源见 magpie 的 [Usage](https://usemagpie.ai/docs/zh/usage) 和 [Quota](https://usemagpie.ai/docs/zh/quota) 文档。

## 镜头外有什么

Magpie Lens 只接受 `GET` 和 `HEAD`。下面这些都不会提供：

- 设置、Provider、Gateway key 和账号管理；
- Requests、Sessions、Context——Usage 的其它 tab；
- CSV 导出、请求内容和用量日志文件的内容；
- 签到、强制刷新 Provider 和「清空用量」；
- 所有写操作和管理 API。

allowlist 之外的路径返回本地 `404` 或 `405`，不会到达 magpie。Lens 将只读脚本和样式表打包进二进制并自动注入页面，禁用管理控件、对应的右键菜单和离开概览的链接。

## 安全地分享

链接就是唯一的门槛。默认的 `127.0.0.1:8093` 只有本机能访问。改之前先想清楚：谁应该看到这一页？

- **局域网：** 设 `LISTEN_ADDR=0.0.0.0:8093`，并在防火墙放行端口。能访问这个地址的人都能看到页面。
- **公网：** 让 Lens 继续监听 loopback，在前面放一层负责 TLS 和认证的反向代理。把它放在域名的根路径上——用子域名最简单。子路径需要改代码，因为注入的 `/_usage/…` 是根路径绝对地址。
- **只给少数人：** 用 Tailscale、WireGuard 这类私有网络，通常比公开登录更简单也更安全。

Magpie Lens 本身没有用户账号、TLS 和限流。

### 响应里可能有什么

Magpie Lens 原样转发 magpie 的 Usage 摘要，不会判断哪些字段敏感：

- Gateway key 标签、账号名，以及 Agent、模型和 Provider 名称；
- session 摘要和用量日志路径，即使页面没有画出来；
- 启用额度时，余额、订阅窗口、账号名和上游状态消息。

完整响应在 `/api/usage`；想确认查看者到底能读到什么，直接打开它。

| key | 是什么 | 会出现在 Lens 里吗 |
| :-- | :-- | :-- |
| web 登录 key | 用来登录 `magpie web` | 不会 |
| Gateway key | 客户端调用 magpie 网关用的 key | 标签会，secret 不会 |
| Provider API key | 你在服务商的凭据 | 原始 key 不会；保存的名字可能会出现 |

原始凭据不在 Usage 响应里。web 登录 key 只留在 Lens 进程；Gateway key 的 secret 和 Provider API key 不会发出去。但名称和标签会。

「隐藏账号」只影响当前浏览器的显示，API 响应里仍可能包含账号名。

可选的外观文件会作为 JavaScript 发给查看者，不要在里面放秘密。

### 分享之前

- [ ] 用你准备分享的链接在无痕窗口里打开一遍。
- [ ] 检查范围、时区和是否显示了 Allowances。
- [ ] 检查有没有不想公开的 Gateway key、账号、模型和 Provider 名称。
- [ ] 如需关闭共享页面上的额度展示，设 `USAGE_PROXY_QUOTAS=0`。
- [ ] 如果页面要离开本机，在前面加 TLS 和认证。
- [ ] 更新 magpie 之后，检查有没有控件重新出现。

一个最小的 nginx 前置（省略证书配置）：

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

## 调整镜头

### 时间范围和时区

页面有自己的范围选择器，也会记住查看者上一次的固定选项。页面 URL 里的 `period` 会在加载时覆盖它；固定选项是 `today`、`last:24h`（或任意 `last:Nh`，1–720）、`7d`、`30d` 和 `all`。页面 URL 里的自定义日期范围会被代理接受，但页面自己会忽略；自定义范围请在页面里选，或者用 `/api/usage`。

JSON 接口 `/api/usage` 也接受 `period` 和 `tz`。页面会把查看者浏览器所在的时区发过去；页面上没有强制指定其它时区的参数。

| 查询 | 含义 |
| :-- | :-- |
| `period=today` | 从本地午夜开始 |
| `period=7d`、`period=30d` | 最近 7 天或 30 天，从本地午夜开始 |
| `period=all` | magpie 记录的全部 |
| `period=last:24h` | 到当前为止的窗口；1–720 小时 |
| `period=2026-11-01..2026-11-30` | 日期范围；`/api/usage` 或页面的选择器 |
| `period=2026-11-01T09:00..2026-11-02T18:00` | 时间范围；只用于 `/api/usage` |
| `tz=Asia%2FShanghai` | IANA 时区，URL 编码；只用于 `/api/usage` |

```text
http://127.0.0.1:8093/?view=usage&tab=usage&period=7d
http://127.0.0.1:8093/?view=usage&tab=usage&period=last:24h
http://127.0.0.1:8093/api/usage?period=2026-11-01..2026-11-30&tz=Asia%2FShanghai
```

页面使用查看者浏览器所在的时区；浏览器报不上来时就由 magpie 用自己的。页面只接受 `view=usage`；打开 `/` 会重定向到 `/?view=usage`，缺少 `tab=usage` 时会自动补上。页面读取后会把 `period` 从地址栏去掉；想分享同一个范围，保留原始链接。

### 换个样子

把 `USAGE_ENHANCEMENT_JS` 指向一个本地 JavaScript 模块，默认导出一段 CSS 字符串：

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
MAGPIE_WEB_KEY='你的 k 值' \
go run .
```

示例文件见 [`examples/theme.js`](examples/theme.js)。

文件在启动时读取；改完要重启。它在页面加载后运行在 Web Worker 里，只有返回的 CSS 字符串会被应用；文件不存在、写错或超时，原页面保持不变。文件和返回的 CSS 都限制在 128 KiB；worker 最多等 3 秒。

这个文件是公开的：浏览器会以 `/_usage/appearance.js` 请求它。把它当成你要发布的代码。

## 出问题的时候

| 看到什么 | 怎么办 |
| :-- | :-- |
| `MAGPIE_UPSTREAM_URL must be an http(s) URL without credentials, query or fragment` | 用 `magpie web` 的基础地址，例如 `http://127.0.0.1:3430`。 |
| `MAGPIE_WEB_KEY must be a Magpie web sign-in key` | 复制 magpie 打印的链接里的 `k` 值。它至少要有 16 个字符。 |
| `Could not reach Magpie web for sign-in` | `magpie web` 在运行、地址能访问吗？如果上游是 HTTPS，证书必须受信任。Lens 的上游连接不走 `HTTP_PROXY`/`HTTPS_PROXY`。 |
| `Magpie web sign-in returned HTTP 401`（或其它状态码） | key 不对或已经变了。用当前 key 重启 Lens。 |
| `Magpie web did not return its sign-in cookie` | URL 多半指向了 `magpie web` 以外的服务。 |
| 页面显示 `Magpie Usage is unavailable`（502） | 上游返回了错误，或者不是预期的 HTML/JSON。确认 `magpie web` 正常、key 仍有效；key 变了或登录过期后重启 Lens。 |
| Allowances 是空的 | 确认 `USAGE_PROXY_QUOTAS` 未设置或为 `1`，并检查 Magpie 上游的 Usage 概览是否已有额度数据。 |
| 外观没有变化 | 看启动日志里有没有 `Usage appearance script skipped`，检查文件路径、默认导出和 128 KiB 限制；改完要重启。 |
| 别的设备打不开 | 默认只监听 `127.0.0.1`。设 `LISTEN_ADDR=0.0.0.0:8093`，并放行端口。 |
| `address already in use` | 端口被别的进程占了。改 `LISTEN_ADDR`。 |
| 更新 magpie 后管理控件又出现了 | 更新 Magpie Lens，让它匹配上游的 Usage 页面。 |

## 它怎么工作

```text
查看者浏览器 ──GET/HEAD──▶ Magpie Lens ──只转发允许的读──▶ magpie web
                              持有 web 登录 key
```

启动时，Magpie Lens 登录 `magpie web` 并保留登录 cookie。之后每个查看者请求都由 Lens 处理。登录 cookie 留在 Lens 里；查看者的 cookie、Authorization 和转发头不会发给上游。magpie 看到的是 Lens 的请求，不是每个查看者。

key 不会写进响应，Lens 的报错里也不会打印它。

### 设置

| 变量 | 默认值 | 作用 |
| :-- | :-- | :-- |
| `MAGPIE_UPSTREAM_URL` | —（必填） | 已登录的 `magpie web` 基础地址，例如 `http://127.0.0.1:3430`。 |
| `MAGPIE_WEB_KEY` | —（必填） | web 登录 key，也就是 magpie 打印的链接里的 `k`。 |
| `LISTEN_ADDR` | `127.0.0.1:8093` | Lens 监听的地址。局域网用 `0.0.0.0:8093`。 |
| `USAGE_PROXY_QUOTAS` | `1` | 转发普通额度和额度历史读取。设为 `0` 可关闭两者。 |
| `USAGE_ENHANCEMENT_JS` | 未设置 | 本地 JavaScript 模块路径，默认导出 CSS。 |

`USAGE_PROXY_*`、`USAGE_*` 和 Go module 名沿用早期的工作名，这一版保持不变。

### 它提供什么

| 路径 | 会发生什么 |
| :-- | :-- |
| `/` | magpie 的 Usage 页，自动加载内置只读脚本和样式，配置了外观模块时再加载外观脚本 |
| `/api/usage` | Usage 摘要，原样转发 |
| `/api/state` | 本地的空 shell 状态，让页面能启动而不暴露设置 |
| `/boot.js` | 本地 boot stub，带当前资源版本 |
| `/api/usage/quotas`、`/api/usage/quotas/history` | `USAGE_PROXY_QUOTAS` 未设置或为 `1` 时转发，丢弃强制刷新参数。否则返回 `[]`。 |
| `/api/usage/checkins/off` | 本地 `[]` |
| `/_usage/readonly.css`、`/_usage/readonly.js` | Lens 内置的只读样式和脚本 |
| `/_usage/appearance.js`、`/_usage/appearance-*.js` | 可选的外观脚本 |
| 静态资源 | 只提供 Usage 页需要的文件：根目录资源，以及 `plugins/`、`icons/`、`fonts/` |
| 其它 | `404`；非 `GET`/`HEAD` 方法返回 `405` |

每条路由只转发它允许的查询参数；其它参数会被拒绝或丢弃。Lens 不跟随上游重定向，上游异常时返回通用的 `502`，并在所有响应上加 `Cache-Control: no-store`。

### 限制

- Go 1.22 或更新版本。
- 上游请求 12 秒超时；服务器允许 5 秒读取请求头、10 秒读、20 秒写、60 秒空闲。
- Usage 页面响应上限 4 MiB；外观模块 128 KiB。
- 代理的 `period` 接受 `last:1h` 到 `last:720h`，或不到 11 年的自定义范围。

## 开发

```sh
go build -o magpie-lens .
go test -race ./...
```

Magpie Lens 是一个独立的 Go 程序。Usage 页和它的资源来自它所连接的 magpie 实例；升级 magpie 后，检查页面上有没有控件重新出现。

## 许可

[MIT](LICENSE)
