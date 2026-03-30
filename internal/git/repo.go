package git

import (
	"os/exec"
	"strings"
)

// Repo 表示一个 Git 仓库
type Repo struct {
	Path string
}

// CommitInfo 表示最后一次提交信息
type CommitInfo struct {
	Hash      string
	Time      string
	Author    string
	Subject   string
}

// GetLastCommit 获取分支的最后一次提交信息
func (r *Repo) GetLastCommit(branch string) (*CommitInfo, error) {
	// 获取提交时间、作者、消息
	cmd := exec.Command("git", "log", "-1", "--format=%h|%ai|%an|%s", branch)
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	parts := strings.SplitN(strings.TrimSpace(string(output)), "|", 4)
	if len(parts) != 4 {
		return nil, nil
	}

	return &CommitInfo{
		Hash:    parts[0],
		Time:    parts[1],
		Author:  parts[2],
		Subject: parts[3],
	}, nil
}

// HasUncommittedChanges 检查是否有未提交的修改
func (r *Repo) HasUncommittedChanges() (bool, error) {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}
	// 如果有输出，说明有未提交的修改
	return len(strings.TrimSpace(string(output))) > 0, nil
}

// GetCurrentBranch 获取当前分支名
func (r *Repo) GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// GetLocalBranches 获取所有本地分支
func (r *Repo) GetLocalBranches() ([]string, error) {
	cmd := exec.Command("git", "branch", "--format=%(refname:short)")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var branches []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			branches = append(branches, line)
		}
	}
	return branches, nil
}

// PullBranch 切换到指定分支并执行 git pull
func (r *Repo) PullBranch(branch string) (string, error) {
	var result strings.Builder

	// 切换到分支
	checkoutCmd := exec.Command("git", "checkout", branch)
	checkoutCmd.Dir = r.Path
	checkoutOutput, err := checkoutCmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	result.WriteString(string(checkoutOutput))

	// 执行 pull
	pullCmd := exec.Command("git", "pull", "--ff-only")
	pullCmd.Dir = r.Path
	pullOutput, err := pullCmd.CombinedOutput()
	if err != nil {
		result.WriteString("\nPull error: " + err.Error())
	}
	result.WriteString(string(pullOutput))

	return result.String(), nil
}

// GetPullSummary 获取 pull 后的更新摘要
func (r *Repo) GetPullSummary(branch string) (string, error) {
	// 获取最近的提交日志
	cmd := exec.Command("git", "log", "--oneline", "-5")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}
