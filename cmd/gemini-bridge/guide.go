package main

import "fmt"

// printGuide 是 GeminiBridge by Byman 的中文一键配置向导（特色功能）。
func printGuide() {
	fmt.Print(`
GeminiBridge by Byman — 中文配置向导
=====================================
把 Gemini 网页版接成本地 MCP，用网页版额度让它操作你的电脑。
本项目非 Google 官方产品，与 Google 无关。

第 1 步：启动
  gemini-bridge start --tunnel cloudflare_quick
  首次启动会在 .mcp-artifacts/secret-key.txt 生成接入密钥（48 位十六进制）。
  控制台地址：http://127.0.0.1:8787/admin

第 2 步：拿到连接地址
  启动后控制台会显示带 secret-key 的公网 MCP 地址，复制它。
  地址里含密钥，不要发给任何人，不要截图外传。

第 3 步：填进 Gemini 网页版
  打开 gemini.google.com → 更多 → 自定义 MCP 连接
  粘贴第 2 步的地址，保存。
  对话里 @ 这个连接器，即可让 Gemini 调用本地工具。

第 4 步：权限（安全默认）
  默认只读：只能看启动目录内的文件。
  需要写文件/跑命令时，在控制台逐项打开，或启动加 --full-control。
  授权目录默认只有启动目录；要扩大用 --root 指定，别图省事开全盘。

第 5 步：用完关掉
  gemini-bridge stop
  隧道地址是一次性的，关掉即失效；密钥泄露就删 secret-key.txt 重启换新。

安全提醒：这等于把本地执行权限交给网页端 AI。只在自己电脑上跑，
密钥当密码保管，重要文件先备份。
`)
}
