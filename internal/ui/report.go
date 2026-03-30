package ui

import (
	"fmt"
	"strings"

	"batch_git_pull/pkg/models"
)

// BuildSummary 构建简报输出（表格形式）
func BuildSummary(summary models.Summary) string {
	var sb strings.Builder

	// 标题
	sb.WriteString(Colors.Header.Render("═ 批量更新简报 ═"))
	sb.WriteString("\n\n")

	// 统计概览
	sb.WriteString(Colors.Info.Render("📊 统计概览"))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("  总仓库数：%d  |  已处理：%d  |  已跳过：%d  |  分支总数：%d  |  成功：%d  |  失败：%d\n",
		summary.TotalRepos, summary.ProcessedRepos, summary.SkippedRepos,
		summary.TotalBranches, summary.SuccessBranches, summary.FailedBranches))

	sb.WriteString("\n")
	sb.WriteString(Colors.Header.Render("─ 仓库详情 ─"))
	sb.WriteString("\n\n")

	for _, repo := range summary.RepoReports {
		// 仓库标题
		sb.WriteString(FormatRepoName(repo.RepoName))
		sb.WriteString(" ")
		sb.WriteString(Colors.Muted.Render(fmt.Sprintf("(%s)", repo.RepoPath)))
		sb.WriteString("\n\n")

		if repo.HasUncommitted {
			sb.WriteString(Colors.Warning.Render("  ⚠ 有未提交的修改，已跳过"))
			sb.WriteString("\n\n")
			continue
		}

		if len(repo.BranchResults) == 0 {
			sb.WriteString(Colors.Muted.Render("  无本地分支"))
			sb.WriteString("\n\n")
			continue
		}

		// 表头
		sb.WriteString(Colors.Header.Render("  分支"))
		sb.WriteString("  | ")
		sb.WriteString(Colors.Header.Render("状态"))
		sb.WriteString(" | ")
		sb.WriteString(Colors.Header.Render("提交时间"))
		sb.WriteString("       | ")
		sb.WriteString(Colors.Header.Render("作者"))
		sb.WriteString("       | ")
		sb.WriteString(Colors.Header.Render("提交消息"))
		sb.WriteString("\n")

		// 表头分隔线
		sb.WriteString(Colors.Muted.Render("  ──────┼─────────┼──────────────────────┼─────────────────┼──────────────────────────────"))
		sb.WriteString("\n")

		// 分支详情
		for _, result := range repo.BranchResults {
			// 分支名
			branchStr := fmt.Sprintf("  %-12s", FormatBranch(result.Branch))
			sb.WriteString(branchStr)
			sb.WriteString(" | ")

			// 状态
			statusStr := "✓ 已更新"
			if !result.Success {
				statusStr = Colors.Error.Render("✗ 失败")
			} else if result.Output != "" && strings.Contains(result.Output, "Already up to date") {
				statusStr = Colors.Muted.Render("已是最新")
			}
			sb.WriteString(fmt.Sprintf(" %-8s", statusStr))
			sb.WriteString(" | ")

			// 提交信息
			if result.LastCommit != nil {
				// 时间（只显示日期部分）
				timeStr := result.LastCommit.Time
				if len(timeStr) > 19 {
					timeStr = timeStr[:19]
				}
				sb.WriteString(Colors.Muted.Render(fmt.Sprintf(" %-20s", timeStr)))
				sb.WriteString(" | ")

				// 作者（截断过长名字）
				author := result.LastCommit.Author
				if len(author) > 15 {
					author = author[:12] + "..."
				}
				sb.WriteString(Colors.Muted.Render(fmt.Sprintf(" %-15s", author)))
				sb.WriteString(" | ")

				// 提交消息（截断过长消息）
				subject := result.LastCommit.Subject
				if len(subject) > 28 {
					subject = subject[:25] + "..."
				}
				sb.WriteString(Colors.Muted.Render(fmt.Sprintf(" %s", subject)))
			} else {
				sb.WriteString(Colors.Muted.Render("                      |                 | "))
			}

			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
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
