package cmd

import (
	"fmt"
	"os"

	"batch_git_pull/internal/scanner"
	"batch_git_pull/internal/updater"
	"batch_git_pull/internal/ui"
	"batch_git_pull/pkg/models"

	"github.com/spf13/cobra"
)

// Colors 导入 UI 样式
var Colors = ui.Colors

var (
	dir string
)

var rootCmd = &cobra.Command{
	Use:   "batch_git_pull",
	Short: "批量更新二级目录下的 Git 仓库",
	Long:  `依次进入指定目录下的所有二级目录，检查 Git 仓库状态并更新每个本地分支。`,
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
		fmt.Println(ui.FormatWarning("未找到任何二级目录"))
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
		fmt.Println(Colors.Muted.Render(fmt.Sprintf("跳过 %d 个非 Git 目录", len(nonGitRepos))))
	}
	fmt.Println()

	// 创建更新器
	up := updater.NewUpdater(
		func(current, total int) {
			fmt.Print("\r" + ui.BuildProgressBar(current, total, 30))
		},
		func(phase, repo, branch string) {
			fmt.Print("\r" + ui.BuildProgressInfo(phase, repo, branch))
		},
	)

	// 执行更新
	summary := up.UpdateAll(gitRepos)

	fmt.Println("\n")
	fmt.Println(ui.BuildSummary(summary))
}
