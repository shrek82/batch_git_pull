package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Colors 定义颜色方案
var Colors = struct {
	Success   lipgloss.Style
	Warning   lipgloss.Style
	Error     lipgloss.Style
	Info      lipgloss.Style
	Muted     lipgloss.Style
	Header    lipgloss.Style
	Highlight lipgloss.Style
}{
	Success:   lipgloss.NewStyle().Foreground(lipgloss.Color("42")),   // 绿色
	Warning:   lipgloss.NewStyle().Foreground(lipgloss.Color("220")),  // 黄色
	Error:     lipgloss.NewStyle().Foreground(lipgloss.Color("196")),  // 红色
	Info:      lipgloss.NewStyle().Foreground(lipgloss.Color("39")),   // 蓝色
	Muted:     lipgloss.NewStyle().Foreground(lipgloss.Color("241")),  // 灰色
	Header:    lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Bold(true),  // 亮黄色加粗
	Highlight: lipgloss.NewStyle().Foreground(lipgloss.Color("201")),  // 粉色
}

// Layout 布局样式
var Layout = struct {
	Card     lipgloss.Style
	Divider  lipgloss.Style
	RepoName lipgloss.Style
	Branch   lipgloss.Style
}{
	Card:     lipgloss.NewStyle().Padding(0, 2),
	Divider:  lipgloss.NewStyle().Foreground(lipgloss.Color("238")).SetString("────────────────────────────────────────"),
	RepoName: lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true),  // 青色
	Branch:   lipgloss.NewStyle().Foreground(lipgloss.Color("117")),            // 浅蓝色
}

// FormatSuccess 格式化成功消息
func FormatSuccess(msg string) string {
	return Colors.Success.Render("✓ " + msg)
}

// FormatWarning 格式化警告消息
func FormatWarning(msg string) string {
	return Colors.Warning.Render("⚠ " + msg)
}

// FormatError 格式化错误消息
func FormatError(msg string) string {
	return Colors.Error.Render("✗ " + msg)
}

// FormatInfo 格式化信息消息
func FormatInfo(msg string) string {
	return Colors.Info.Render("ℹ " + msg)
}

// FormatRepoName 格式化项目名称
func FormatRepoName(name string) string {
	return Layout.RepoName.Render(name)
}

// FormatBranch 格式化分支名
func FormatBranch(name string) string {
	return Layout.Branch.Render(name)
}
