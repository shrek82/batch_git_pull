package ui

import (
	"fmt"
	"strings"

	"batch_git_pull/pkg/models"
)

// 表格列宽配置
const (
	colBranchWidth   = 18
	colStatusWidth   = 10
	colTimeWidth     = 20
	colAuthorWidth   = 15
	colSubjectWidth  = 30
)

// BuildRepoReport 构建单个仓库的报告
func BuildRepoReport(report models.RepoReport) string {
	var sb strings.Builder

	// 仓库标题
	sb.WriteString("\n")
	sb.WriteString(Colors.Header.Render("┌ "))
	sb.WriteString(FormatRepoName(report.RepoName))
	sb.WriteString(Colors.Muted.Render(fmt.Sprintf(" (%s)", report.RepoPath)))
	sb.WriteString(Colors.Header.Render(" ──────────────────────────────────────────────"))
	sb.WriteString("\n")

	if report.HasUncommitted {
		sb.WriteString(Colors.Warning.Render("  ⚠ 有未提交的修改，已跳过"))
		sb.WriteString("\n")
		return sb.String()
	}

	if len(report.BranchResults) == 0 {
		sb.WriteString(Colors.Muted.Render("  无本地分支"))
		sb.WriteString("\n")
		return sb.String()
	}

	// 表头
	sb.WriteString(fmt.Sprintf("  %-18s | %-10s | %-20s | %-15s | %s\n",
		Colors.Header.Render("分支"),
		Colors.Header.Render("状态"),
		Colors.Header.Render("提交时间"),
		Colors.Header.Render("作者"),
		Colors.Header.Render("提交消息")))

	// 分支详情
	for _, result := range report.BranchResults {
		// 分支名
		branchName := padRight(result.Branch, colBranchWidth)

		// 状态
		statusText := "✓ 已更新"
		statusColor := Colors.Success
		if !result.Success {
			statusText = "✗ 失败"
			statusColor = Colors.Error
		} else if result.Output != "" && strings.Contains(result.Output, "Already up to date") {
			statusText = "已是最新"
			statusColor = Colors.Muted
		}
		statusStr := statusColor.Render(padRight(statusText, colStatusWidth))

		// 时间和作者
		var timeStr, authorStr, subjectStr string
		if result.LastCommit != nil {
			time := result.LastCommit.Time
			if len(time) > 19 {
				time = time[:19]
			}
			timeStr = padRight(time, colTimeWidth)

			author := result.LastCommit.Author
			if len(author) > colAuthorWidth-3 {
				author = author[:colAuthorWidth-3] + "..."
			}
			authorStr = padRight(author, colAuthorWidth)

			subject := result.LastCommit.Subject
			if len(subject) > colSubjectWidth-3 {
				subject = subject[:colSubjectWidth-3] + "..."
			}
			subjectStr = subject
		} else {
			timeStr = padRight("", colTimeWidth)
			authorStr = padRight("", colAuthorWidth)
			subjectStr = ""
		}

		// 组装行
		row := fmt.Sprintf("  %s | %s | %s | %s | %s",
			FormatBranch(branchName),
			statusStr,
			Colors.Muted.Render(timeStr),
			Colors.Muted.Render(authorStr),
			Colors.Muted.Render(subjectStr))
		sb.WriteString(row)
		sb.WriteString("\n")
	}

	return sb.String()
}

// BuildSummary 构建最终汇总简报
func BuildSummary(summary models.Summary) string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(Colors.Header.Render("═ 更新完成 ═"))
	sb.WriteString("\n\n")

	// 统计概览
	sb.WriteString(Colors.Info.Render("📊 统计概览"))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("  总仓库数：%d  |  已处理：%d  |  已跳过：%d  |  分支总数：%d  |  成功：%d  |  失败：%d\n",
		summary.TotalRepos, summary.ProcessedRepos, summary.SkippedRepos,
		summary.TotalBranches, summary.SuccessBranches, summary.FailedBranches))

	if summary.FailedBranches > 0 {
		sb.WriteString("\n")
		sb.WriteString(Colors.Error.Render("⚠ 有失败的分支，请检查上方输出"))
		sb.WriteString("\n")
	}

	return sb.String()
}

// BuildProgressWithStatus 构建带状态的进度条
func BuildProgressWithStatus(current, total int, width int) string {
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
	return Colors.Info.Render(bar) + Colors.Muted.Render(fmt.Sprintf(" %d/%d (%.0f%%)", current, total, percent*100))
}

// BuildSkippedMessage 构建跳过提示信息
func BuildSkippedMessage(repoName string) string {
	return Colors.Warning.Render(fmt.Sprintf("⚠ %s: 有未提交的修改，已跳过", repoName))
}

// BuildCompletionMessage 构建完成消息
func BuildCompletionMessage(success, failed, skipped int) string {
	parts := []string{
		Colors.Success.Render(fmt.Sprintf("✓ %d 个仓库更新完成", success)),
	}
	if failed > 0 {
		parts = append(parts, Colors.Error.Render(fmt.Sprintf("✗ %d 个分支更新失败", failed)))
	}
	if skipped > 0 {
		parts = append(parts, Colors.Warning.Render(fmt.Sprintf("⚠ %d 个仓库被跳过", skipped)))
	}
	return strings.Join(parts, " · ")
}

// padRight 右侧填充字符串到指定宽度（忽略 ANSI 转义序列）
func padRight(s string, width int) string {
	actualLen := len(s)
	if actualLen >= width {
		return s
	}
	return s + strings.Repeat(" ", width-actualLen)
}
