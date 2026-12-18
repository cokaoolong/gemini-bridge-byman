# GeminiBridge by Byman（Byman 桥）

把 Gemini 网页版接成本地 MCP，让网页版 AI 能操作你的电脑干活——用你已经付了钱的网页版额度当 Agent，不用再买 API。

> 本项目非 Google 官方产品，与 Google 无关。Gemini 是 Google 的商标，本项目仅为第三方互操作工具。

## 来源与协议

本项目基于 [ssesweb/local-mcp](https://github.com/ssesweb/local-mcp) 与 [x500x/local-mcp-go](https://github.com/x500x/local-mcp-go) 二次开发，遵循 Apache 2.0 协议。原作者 Tong Li 的版权声明保留在 [NOTICE](NOTICE) 文件中，未做任何删改。

## 本版改动

- **安全默认**：授权目录默认只有启动目录（上游默认全盘）；本地 Agent 调度默认关闭；AppleScript 默认关闭。写文件、Shell、截图、GUI 等权限上游本就默认关闭，保持不变。
- **更新源禁用**：未配置发布仓库前，更新检查默认关闭，不会拉取上游二进制冒充本版更新。
- **中文配置向导**：新增 `gemini-bridge guide` 命令，终端里直接看接入步骤。
- **小白一键模式**：双击启动自动开隧道、复制连接地址到剪贴板、打开 Gemini 网页版，只需粘贴保存（见下）。
- **换皮与精简**：品牌、二进制名、模块路径更换；移除 Android 工程（桌面优先）；中文界面文案品牌更新。
- 环境变量名（如 `SECRET_KEY`、`ALLOW_SHELL`）与上游保持兼容，老配置可直接迁移。

## 安装

下载对应平台二进制（Windows / Linux amd64），放到任意目录即可，无需安装。

## 使用

### 小白一键模式（推荐）

**双击程序就行，全程只做两步：双击 + 粘贴。**

1. 双击 `gemini-bridge-windows-amd64.exe`（Linux 直接运行二进制、无参数）。程序自动启动服务、开启 Cloudflare 临时隧道、把带密钥的连接地址复制到剪贴板，并自动打开 Gemini 网页版。
2. 在 Gemini 网页版点顶部「关联应用」标签（或直达 gemini.google.com/customize/connectors），点页面右上角「+」按钮（创建自定义应用；页面上没有「MCP 连接」字样，别找它），名称随便填（如 GeminiBridge），「MCP 服务器网址」粘贴地址，点「连接」。对话中 @ 这个应用，即可让 Gemini 调用本地工具。

控制台会用中文大字提示进度；隧道没开起来（多半是网络拦了）会给出换网络重试的提示并打开本地控制台。剪贴板不可用时地址会打印在控制台，手动复制即可。

关闭一键模式：`gemini-bridge start --no-auto`。带参数启动默认不走一键模式，需要时加 `--auto` 强制开启。

### 手动模式

```bash
# 看中文向导
gemini-bridge guide

# 启动（Cloudflare 临时隧道，生成公网 MCP 地址）
gemini-bridge start --tunnel cloudflare_quick

# 只在本机用（不暴露公网）
gemini-bridge start --local-only

# 停止
gemini-bridge stop
```

启动后打开控制台 `http://127.0.0.1:8787/admin`，复制带 `secret-key` 的 MCP 地址。

## 配置 Gemini 网页版

1. 打开 gemini.google.com（一键模式会自动打开），点顶部「关联应用」标签（或直达 gemini.google.com/customize/connectors）。
2. 点页面右上角「+」按钮（创建自定义应用；页面上没有「MCP 连接」字样，别找它）。
3. 名称随便填（如 GeminiBridge），「MCP 服务器网址」粘贴带密钥的 MCP 地址，点「连接」。
4. 对话中 @ 这个应用，即可让 Gemini 调用本地工具。
5. 任务模式设为「全部允许」可减少权限弹窗——但请先读下面的安全提醒。

## 安全提醒

- 这等于把本地执行权限交给网页端 AI。**只在自己的电脑上跑。**
- 连接地址里含接入密钥（首次启动随机生成，存于 `.mcp-artifacts/secret-key.txt`），当密码保管，不要截图外传。泄露后删掉该文件重启即可换新。
- 默认只读、只授权启动目录。需要写文件/跑命令时在控制台逐项开启，或用 `--full-control`（慎用）。
- 扩大授权目录用 `--root` 指定具体目录，不要开全盘。
- 隧道地址为一次性临时地址，用完执行 `gemini-bridge stop` 关闭。
- 重要文件先备份。AI 操作不可逆，删错文件没人赔。

## 协议

Apache 2.0，见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。
