package updater

import (
	"batch_git_pull/internal/git"
	"batch_git_pull/pkg/models"
)

// Updater 处理批量更新
type Updater struct {
	progress func(current, total int)
	status   func(phase, repo, branch string)
	report   func(report models.RepoReport) // 实时报告回调
}

// NewUpdater 创建更新器
func NewUpdater(
	progressFn func(current, total int),
	statusFn func(phase, repo, branch string),
	reportFn func(report models.RepoReport),
) *Updater {
	return &Updater{
		progress: progressFn,
		status:   statusFn,
		report:   reportFn,
	}
}

// UpdateRepo 更新单个仓库的所有本地分支
func (u *Updater) UpdateRepo(repoName, repoPath string) models.RepoReport {
	report := models.RepoReport{
		RepoName: repoName,
		RepoPath: repoPath,
	}

	repo := &git.Repo{Path: repoPath}

	// 检查是否有未提交的修改
	hasUncommitted, err := repo.HasUncommittedChanges()
	if err != nil {
		report.BranchResults = append(report.BranchResults, models.UpdateResult{
			Branch:  "unknown",
			Success: false,
			Error:   "检查状态失败：" + err.Error(),
		})
		return report
	}

	report.HasUncommitted = hasUncommitted
	if hasUncommitted {
		return report // 有未提交修改，跳过
	}

	// 获取所有本地分支
	branches, err := repo.GetLocalBranches()
	if err != nil {
		report.BranchResults = append(report.BranchResults, models.UpdateResult{
			Branch:  "unknown",
			Success: false,
			Error:   "获取分支失败：" + err.Error(),
		})
		return report
	}

	// 依次更新每个分支
	for _, branch := range branches {
		if u.status != nil {
			u.status("更新中", repoName, branch)
		}

		output, err := repo.PullBranch(branch)
		result := models.UpdateResult{
			RepoName: repoName,
			Branch:   branch,
			Success:  err == nil,
			Output:   output,
		}
		if err != nil {
			result.Error = err.Error()
		}

		// 获取最后一次提交信息
		lastCommit, err := repo.GetLastCommit(branch)
		if err == nil && lastCommit != nil {
			result.LastCommit = &models.LastCommit{
				Hash:    lastCommit.Hash,
				Time:    lastCommit.Time,
				Author:  lastCommit.Author,
				Subject: lastCommit.Subject,
			}
		}

		report.BranchResults = append(report.BranchResults, result)
	}

	return report
}

// UpdateAll 批量更新所有仓库
func (u *Updater) UpdateAll(repos []models.UpdateTask) models.Summary {
	summary := models.Summary{
		TotalRepos: len(repos),
	}

	for i, task := range repos {
		// 先更新当前仓库名，再显示进度
		if u.progress != nil {
			u.progress(i+1, len(repos))
		}

		report := u.UpdateRepo(task.RepoName, task.RepoPath)
		summary.RepoReports = append(summary.RepoReports, report)

		// 实时报告
		if u.report != nil {
			u.report(report)
		}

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
	}

	return summary
}
