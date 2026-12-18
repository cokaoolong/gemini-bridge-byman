package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/byman/gemini-bridge-byman/internal/tools"
)

// 小白一键模式：双击（零参数）或 --auto 启动时，自动开 QuickTunnel 隧道，
// 隧道连上后把带密钥的 MCP 地址复制到剪贴板、打开 Gemini 网页版，
// 控制台中文大字提示粘贴位置。用户只做双击 + 粘贴两步。
// --no-auto / --local-only / --no-open 时不进入一键模式。

const geminiWebURL = "https://gemini.google.com/"

type autoMode struct {
	done   atomic.Bool // 成功提示/复制/开页只做一次，隧道重连不重复打扰
	failed atomic.Bool // 失败提示只打一次；之后自动重连成功仍会走成功提示
}

func (a *autoMode) printStarting() {
	fmt.Print(`
============================================================
  GeminiBridge by Byman — 一键模式启动中
============================================================
  正在启动服务并开启公网隧道，请稍等十几秒……
  好了之后连接地址会自动复制到剪贴板，
  并自动打开 Gemini 网页版，你只需粘贴保存。
============================================================
`)
}

// onTunnelConnected 隧道连上后调用：复制地址 + 打开 Gemini + 中文大字步骤。
// mcpURL 必须带 secret-key（公网隧道强制密钥的现有逻辑不变，这里不绕过）。
func (a *autoMode) onTunnelConnected(mcpURL string) {
	if mcpURL == "" || !strings.Contains(mcpURL, "secret-key=") {
		return // 没带密钥的公网地址绝不往外递
	}
	if !a.done.CompareAndSwap(false, true) {
		return
	}
	copied := copyToClipboard(mcpURL)
	_ = tools.OpenInOS(geminiWebURL)
	fmt.Print(`
============================================================
`)
	if copied {
		fmt.Print("  ✅ 已复制！去 Gemini 粘贴保存\n")
	} else {
		fmt.Print("  ⚠️ 没能自动复制（没找到剪贴板工具），请手动复制下面这行地址\n")
	}
	fmt.Printf(`
  连接地址（含密钥，别发给任何人）：
  %s

  接下来按这个顺序点（页面上没有「MCP 连接」字样，别找它）：
  1. 浏览器已打开 Gemini 网页版（没打开就自己进 gemini.google.com）
  2. 点顶部「关联应用」标签
     （或浏览器地址栏直接输入 gemini.google.com/customize/connectors）
  3. 点页面右上角的「+」按钮（创建自定义应用）
  4. 弹窗里「名称」随便填，比如 GeminiBridge
  5. 「MCP 服务器网址」一栏粘贴刚才复制的地址（Ctrl+V）
  6. 点「连接」
  7. 回到对话 @ 这个应用，就能让 Gemini 操作这台电脑了

  安全提醒：
  - 这等于把本地操作权限交给网页端 AI，只在自己电脑上用。
  - 默认只读、只授权本程序所在目录；写文件/跑命令要在控制台逐项开。
  - 地址里含密钥，当密码保管，不要截图外传。
  - 用完关掉这个窗口（或运行 gemini-bridge stop），隧道地址随即失效。
============================================================
`, mcpURL)
}

// onTunnelFailed 隧道没开起来时的中文兜底提示，并打开本地控制台方便排查。
func (a *autoMode) onTunnelFailed(adminURL string, err error) {
	if a.done.Load() || !a.failed.CompareAndSwap(false, true) {
		return
	}
	errText := err.Error()
	if r := []rune(errText); len(r) > 160 {
		errText = string(r[:160]) + "……"
	}
	fmt.Printf(`
============================================================
  ⚠️ 公网隧道没开起来：%s

  多半是网络问题（公司/校园网常拦隧道）。可以：
  1. 换个网络（比如手机热点）后重新双击本程序；
  2. 或先打开本地控制台看看状态：%s
     （已尝试自动打开浏览器）
  服务本身还在本机运行，关掉这个窗口即停止。
============================================================
`, errText, adminURL)
	_ = tools.OpenInOS(adminURL)
}
