package main

import (
	"os/exec"
	"runtime"
	"strings"
)

// copyToClipboard 把文本放进系统剪贴板。尽力而为：没有可用工具时返回 false，
// 调用方只打印地址、不报错。地址只进本机剪贴板，不外发。
func copyToClipboard(text string) bool {
	type candidate struct {
		name string
		args []string
	}
	var candidates []candidate
	switch runtime.GOOS {
	case "windows":
		// clip.exe 是 Windows 自带工具；不行再用 PowerShell Set-Clipboard 兜底。
		candidates = []candidate{
			{"clip.exe", nil},
			{"powershell", []string{"-NoProfile", "-NonInteractive", "-Command", "Set-Clipboard -Value ([Console]::In.ReadToEnd())"}},
		}
	case "darwin":
		candidates = []candidate{{"pbcopy", nil}}
	default: // linux 等
		candidates = []candidate{
			{"wl-copy", nil},
			{"xclip", []string{"-selection", "clipboard"}},
			{"xsel", []string{"--clipboard", "--input"}},
		}
	}
	for _, c := range candidates {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, c.args...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return true
		}
	}
	return false
}
