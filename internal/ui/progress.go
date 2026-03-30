package ui

import (
	"fmt"
	"strings"
)

// BuildProgressBar 构建进度条
func BuildProgressBar(current, total int, width int) string {
	if total == 0 {
		return ""
	}

	percent := float64(current) / float64(total)
	filled := int(percent * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return Colors.Info.Render(bar) + Colors.Muted.Render(fmt.Sprintf(" %d/%d", current, total))
}

// BuildProgressInfo 构建进度信息
func BuildProgressInfo(phase string, repo string, branch string) string {
	var parts []string
	if phase != "" {
		parts = append(parts, Colors.Header.Render(phase))
	}
	if repo != "" {
		parts = append(parts, FormatRepoName(repo))
	}
	if branch != "" {
		parts = append(parts, FormatBranch(branch))
	}
	return strings.Join(parts, " → ")
}
