# 深度审计结论（2026-12-19）

## 网络出口
- 无遥测/上报代码（grep telemetry/analytics/beacon 仅命中内部命名）。
- 出站连接仅：用户选定的隧道（Cloudflare/tunnl.gg/localhost.run/frp/Tailscale/P2P）、
  GitHub 更新检查、cloudflared 二进制按需下载（github.com/cloudflare/cloudflared 官方 release）。
- 本地监听默认 127.0.0.1:8787。

## 隧道
- 默认 CONNECTION_MODE=tunnel，但隧道模式未配置时不自动建公网隧道；
  cloudflare_quick 等模式才拉起 cloudflared 临时隧道，地址一次性。
- QuickTunnel 模式下公网访问强制校验 secret-key（server.go 有专门拦截）。

## 鉴权
- 接入密钥：首次启动 crypto/rand 生成 24 字节（48 位十六进制），
  存 .mcp-artifacts/secret-key.txt（0600），校验用 constant-time 比较。
- 支持 secret-key 查询参数/Header/Bearer、OAuth（PKCE S256）+ 可选 control PIN。
- 本地模式（--local-only）下回环地址免密钥——本机进程都能连，属预期行为，已在 README 提醒。
- UI 会话 cookie：HMAC 签名、HttpOnly、30 天。

## 默认权限（危险项已改）
- 【已改】授权根目录上游默认全盘（DetectLocalDrives）→ 改为仅启动目录。
- 【已改】ALLOW_AGENTS（调度本地 AI 引擎）上游默认开 → 改为默认关。
- 【已改】AppleScript 在 macOS 上游默认开 → 改为默认关。
- 上游本就默认关并保持：ALLOW_WRITES / ALLOW_SHELL / ALLOW_UNSAFE_SHELL /
  ALLOW_SCREENSHOT / ALLOW_OPEN / ALLOW_GUI。

## 更新检查
- 上游指向 x500x/local-mcp-go，404 时回退 ssesweb/local-mcp。
- 【已改】DefaultUpdateRepo 置空 + 空仓库时更新检查直接 disabled，
  避免二改版拉取上游二进制。发布建仓后改回新仓库地址。

## 残留风险
- secret-key 出现在 URL 查询参数中，会进浏览器历史/隧道日志；靠一次性隧道地址+可轮换密钥缓解。
- cloudflared 自动下载未见校验和验证（走 HTTPS 官方 release）；介意者可预装 cloudflared 到 PATH。
- 工具面很宽（shell/文件/GUI/Agent 调度），全开等于交出电脑，README 已强提醒。
