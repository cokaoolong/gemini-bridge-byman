package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = old
	b, _ := io.ReadAll(r)
	return string(b)
}

func TestAutoConnectedRequiresSecretAndRunsOnce(t *testing.T) {
	a := &autoMode{}
	// 没带密钥的公网地址：绝不提示/复制。
	out := captureStdout(t, func() { a.onTunnelConnected("https://example.trycloudflare.com/mcp") })
	if out != "" {
		t.Fatalf("no-secret URL should be ignored, got: %s", out)
	}
	url := "https://example.trycloudflare.com/mcp?secret-key=testkey"
	out = captureStdout(t, func() { a.onTunnelConnected(url) })
	if !strings.Contains(out, "去 Gemini 粘贴保存") && !strings.Contains(out, "手动复制") {
		t.Fatalf("expected paste instructions, got: %s", out)
	}
	if !strings.Contains(out, url) || !strings.Contains(out, "安全提醒") {
		t.Fatalf("expected URL and safety note, got: %s", out)
	}
	// 重连不重复打扰。
	out = captureStdout(t, func() { a.onTunnelConnected(url) })
	if out != "" {
		t.Fatalf("second call should be silent, got: %s", out)
	}
}

func TestCopyToClipboardNeverPanics(t *testing.T) {
	// 无剪贴板工具的环境返回 false 即可，不报错不 panic。
	_ = copyToClipboard("https://example.com/mcp?secret-key=x")
}
