package cmd

import (
	"fmt"
	"os"
	"time"

	"batch_git_pull/internal/scanner"
	"batch_git_pull/internal/ui"
	"batch_git_pull/pkg/models"

	"batch_git_pull/internal/git"
	"github.com/spf13/cobra"
)

var (
	dir        string
	maxRetries int
	retryDelay int
	noRetry    bool
)

var rootCmd = &cobra.Command{
	Use:   "batch_git_pull",
	Short: "批量更新 Git 仓库",
	Long:  `依次进入指定目录下的所有子目录，检查 Git 仓库状态并更新每个本地分支。`,
	Run:   runBatchPull,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(ui.FormatError(err.Error()))
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&dir, "dir", "d", ".", "要扫描的目录路径")
	rootCmd.Flags().IntVarP(&maxRetries, "retries", "r", 3, "最大重试次数（仅网络错误）")
	rootCmd.Flags().IntVarP(&retryDelay, "delay", "i", 2, "重试间隔（秒）")
	rootCmd.Flags().BoolVarP(&noRetry, "no-retry", "n", false, "禁用重试")
}

func runBatchPull(cmd *cobra.Command, args []string) {
	// 扫描目录
	fmt.Println(ui.FormatInfo(fmt.Sprintf("扫描目录：%s", dir)))

	repos, err := scanner.ScanChildDirs(dir)
	if err != nil {
		fmt.Println(ui.FormatError(fmt.Sprintf("扫描失败：%v", err)))
		return
	}

	if len(repos) == 0 {
		fmt.Println(ui.FormatWarning("未找到任何子目录"))
		return
	}

	// 过滤出 git 仓库
	var gitRepos []models.UpdateTask
	var nonGitRepos []string
	for _, repo := range repos {
		if repo.IsGitRepo {
			gitRepos = append(gitRepos, models.UpdateTask{
				RepoName: repo.Name,
				RepoPath: repo.Path,
			})
		} else {
			nonGitRepos = append(nonGitRepos, repo.Name)
		}
	}

	if len(gitRepos) == 0 {
		fmt.Println(ui.FormatWarning("未找到任何 Git 仓库"))
		return
	}

	fmt.Println(ui.FormatSuccess(fmt.Sprintf("找到 %d 个 Git 仓库", len(gitRepos))))
	if len(nonGitRepos) > 0 {
		fmt.Println(ui.Colors.Muted.Render(fmt.Sprintf("跳过 %d 个非 Git 目录", len(nonGitRepos))))
	}

	// 显示重试配置
	if noRetry {
		fmt.Println(ui.Colors.Muted.Render("重试：已禁用"))
	} else {
		fmt.Println(ui.Colors.Muted.Render(fmt.Sprintf("重试：最多 %d 次，间隔 %d 秒", maxRetries, retryDelay)))
	}
	fmt.Println()

	// 创建重试配置
	var retryConfig *git.RetryConfig
	if noRetry {
		retryConfig = &git.RetryConfig{
			MaxRetries:  1,
			EnableRetry: false,
		}
	} else {
		retryConfig = &git.RetryConfig{
			MaxRetries:  maxRetries,
			RetryDelay:  time.Duration(retryDelay) * time.Second,
			EnableRetry: true,
		}
	}

	// 执行更新
	total := len(gitRepos)
	summary := models.Summary{
		TotalRepos: total,
	}

	for i, task := range gitRepos {
		current := i + 1

		// 显示项目头信息（包含远程地址）
		repo := &git.Repo{Path: task.RepoPath}
		remoteURL := repo.GetRemoteURL()

		fmt.Println()
		fmt.Println(ui.Colors.Header.Render(fmt.Sprintf("┌─ [%d/%d] %s ──────────────────────────────────────────────", current, total, task.RepoName)))
		fmt.Println(ui.Colors.Muted.Render(fmt.Sprintf("│  远程：%s", remoteURL)))
		fmt.Println(ui.Colors.Muted.Render("│"))
		fmt.Println(ui.Colors.Muted.Render("│  分支进度:"))

		// 更新该仓库
		report := updateSingleRepo(task, repo, current, total, retryConfig)

		// 更新统计
		summary.RepoReports = append(summary.RepoReports, report)
		if report.HasUncommitted {
			summary.SkippedRepos++
		} else {
			summary.ProcessedRepos++
		}
		for _, result := range report.BranchResults {
			summary.TotalBranches++
			if result.Success {
				summary.SuccessBranches++
			} else {
				summary.FailedBranches++
			}
		}

		// 显示项目分割线
		fmt.Println()
	}

	// 显示汇总
	fmt.Println(ui.BuildSummary(summary))
}

// updateSingleRepo 更新单个仓库并显示进度
func updateSingleRepo(task models.UpdateTask, repo *git.Repo, current, total int, retryConfig *git.RetryConfig) models.RepoReport {
	report := models.RepoReport{
		RepoName: task.RepoName,
		RepoPath: task.RepoPath,
	}

	// 检查是否有未提交的修改
	hasUncommitted, err := repo.HasUncommittedChanges()
	if err != nil {
		fmt.Printf("  %s 检查状态失败：%v\n", ui.FormatError("✗"), err)
		report.BranchResults = append(report.BranchResults, models.UpdateResult{
			Branch:  "unknown",
			Success: false,
			Error:   "检查状态失败：" + err.Error(),
		})
		return report
	}

	report.HasUncommitted = hasUncommitted
	if hasUncommitted {
		fmt.Printf("  %s 有未提交的修改，已跳过\n", ui.FormatWarning("⚠"))
		fmt.Println(ui.Colors.Muted.Render("└" + "────────────────────────────────────────────────────────────────"))
		return report
	}

	// 获取所有本地分支
	branches, err := repo.GetLocalBranches()
	if err != nil {
		fmt.Printf("  %s 获取分支失败：%v\n", ui.FormatError("✗"), err)
		report.BranchResults = append(report.BranchResults, models.UpdateResult{
			Branch:  "unknown",
			Success: false,
			Error:   "获取分支失败：" + err.Error(),
		})
		fmt.Println(ui.Colors.Muted.Render("└" + "────────────────────────────────────────────────────────────────"))
		return report
	}

	if len(branches) == 0 {
		fmt.Println(ui.Colors.Muted.Render("│  (无本地分支)"))
		fmt.Println(ui.Colors.Muted.Render("└" + "────────────────────────────────────────────────────────────────"))
		return report
	}

	// 更新每个分支
	for idx, branch := range branches {
		prefix := "  ├─"
		if idx == len(branches)-1 {
			prefix = "  └─"
		}

		// 获取提交信息
		lastCommit, _ := repo.GetLastCommit(branch)
		commitInfo := ""
		if lastCommit != nil {
			timeStr := lastCommit.Time
			if len(timeStr) > 16 {
				timeStr = timeStr[:16]
			}
			subject := lastCommit.Subject
			if len(subject) > 25 {
				subject = subject[:22] + "..."
			}
			commitInfo = ui.Colors.Muted.Render(fmt.Sprintf("[%s] %s - %s", timeStr, lastCommit.Author, subject))
		}

		fmt.Printf("  %s %-22s", prefix, ui.FormatBranch(branch))

		output, attempts, gitErr := repo.PullBranchWithRetry(branch, retryConfig)

		if gitErr != nil {
			// 失败
			fmt.Printf(" %s\n", ui.FormatError("✗ "+gitErr.Message))
			if commitInfo != "" {
				fmt.Printf("     %s\n", commitInfo)
			}
		} else {
			// 成功
			var status string
			if attempts > 1 {
				status = ui.FormatSuccess(fmt.Sprintf("✓ 重试 %d 次", attempts))
			} else if contains(output, "Already up to date") {
				status = ui.Colors.Muted.Render("已是最新")
			} else {
				status = ui.FormatSuccess("✓ 已更新")
			}
			fmt.Printf(" %s\n", status)
			if commitInfo != "" {
				fmt.Printf("     %s\n", commitInfo)
			}
		}

		report.BranchResults = append(report.BranchResults, models.UpdateResult{
			RepoName: task.RepoName,
			Branch:   branch,
			Success:  gitErr == nil,
			Output:   output,
		})
	}

	fmt.Println(ui.Colors.Muted.Render("└" + "────────────────────────────────────────────────────────────────"))
	return report
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
