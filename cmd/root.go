package cmd

import (
	"fmt"
	"os"
	"time"

	"batch_git_pull/internal/scanner"
	"batch_git_pull/internal/updater"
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

	// 创建更新器（实时输出每个仓库的报告）
	total := len(gitRepos)
	current := 0
	lastBranch := ""

	up := updater.NewUpdater(
		func(current, total int) {
			// 进度回调
		},
		func(phase, repo, branch string, attempt int) {
			// 只在分支变化时显示（避免重复显示同一分支）
			if lastBranch != branch {
				lastBranch = branch
				fmt.Printf("  [%d/%d] %-20s → %s\n", current+1, total, ui.FormatRepoName(repo), ui.FormatBranch(branch))
			} else if attempt > 1 {
				// 显示重试状态
				fmt.Printf("  %-20s   %s (尝试 %d/%d)\n", "", ui.FormatWarning("网络错误，重试中..."), attempt, maxRetries)
			}
		},
		func(report models.RepoReport) {
			current++
			lastBranch = "" // 重置分支追踪
			// 显示仓库报告标题
			fmt.Printf("\n[%d/%d] ", current, total)
			fmt.Println(ui.FormatInfo(fmt.Sprintf("完成仓库：%s", report.RepoName)))
			// 实时显示单个仓库报告
			fmt.Print(ui.BuildRepoReport(report))
		},
		updater.WithRetryConfig(retryConfig),
	)

	// 执行更新
	summary := up.UpdateAll(gitRepos)

	// 显示汇总
	fmt.Println(ui.BuildSummary(summary))
}
