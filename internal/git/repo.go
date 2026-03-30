package git

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GitErrorType 定义错误类型
type GitErrorType int

const (
	ErrorTypeNone GitErrorType = iota
	ErrorTypeNetwork           // 网络错误
	ErrorTypeConflict          // 冲突错误
	ErrorTypeNoUpstream        // 无上游分支
	ErrorTypeLocalChanges      // 本地修改未提交
	ErrorTypeUnknown           // 未知错误
)

// GitError 带类型判断的 Git 错误
type GitError struct {
	Type    GitErrorType
	Message string
	Raw     string
}

func (e *GitError) Error() string {
	return e.Message
}

// CommitInfo 表示最后一次提交信息
type CommitInfo struct {
	Hash      string
	Time      string
	Author    string
	Subject   string
}

// Repo 表示一个 Git 仓库
type Repo struct {
	Path string
}

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries  int           // 最大重试次数
	RetryDelay  time.Duration // 重试间隔
	EnableRetry bool          // 是否启用重试
}

// DefaultRetryConfig 默认重试配置
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:  3,
		RetryDelay:  2 * time.Second,
		EnableRetry: true,
	}
}

// classifyError 分类错误类型
func classifyError(output string, err error) GitErrorType {
	if err == nil {
		return ErrorTypeNone
	}

	errMsg := err.Error() + " " + output
	errLower := strings.ToLower(errMsg)

	// 网络相关错误
	if strings.Contains(errLower, "timeout") ||
		strings.Contains(errLower, "unable to resolve") ||
		strings.Contains(errLower, "connection refused") ||
		strings.Contains(errLower, "network is unreachable") ||
		strings.Contains(errLower, "ssl certificate problem") ||
		strings.Contains(errLower, "remote end hung up") ||
		strings.Contains(errLower, "early eof") {
		return ErrorTypeNetwork
	}

	// 冲突错误
	if strings.Contains(errLower, "conflict") ||
		strings.Contains(errLower, "needs merge") ||
		strings.Contains(errLower, "cannot pull with rebase") {
		return ErrorTypeConflict
	}

	// 无上游分支
	if strings.Contains(errLower, "no upstream") ||
		strings.Contains(errLower, "no tracking branch") ||
		strings.Contains(errLower, "does not track any branch") {
		return ErrorTypeNoUpstream
	}

	// 本地修改
	if strings.Contains(errLower, "local changes") ||
		strings.Contains(errLower, "would be overwritten") ||
		strings.Contains(errLower, "uncommitted changes") {
		return ErrorTypeLocalChanges
	}

	return ErrorTypeUnknown
}

// isRetryable 判断错误是否可以重试
func (e *GitError) isRetryable() bool {
	return e.Type == ErrorTypeNetwork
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

// HasUpstream 检查分支是否有上游远程分支
func (r *Repo) HasUpstream(branch string) (bool, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", branch+"@{u}")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		// 没有上游分支
		return false, nil
	}
	return len(strings.TrimSpace(string(output))) > 0, nil
}

// PullBranchWithRetry 切换到指定分支并执行 git pull（带重试）
func (r *Repo) PullBranchWithRetry(branch string, config *RetryConfig) (string, int, *GitError) {
	var lastErr *GitError
	attempts := 1

	// 如果没有配置，使用默认配置
	if config == nil {
		config = DefaultRetryConfig()
	}

	// 切换到分支（不重试）
	checkoutCmd := exec.Command("git", "checkout", branch)
	checkoutCmd.Dir = r.Path
	checkoutOutput, err := checkoutCmd.CombinedOutput()
	if err != nil {
		return string(checkoutOutput), 0, &GitError{
			Type:    ErrorTypeUnknown,
			Message: fmt.Sprintf("切换分支失败：%v", err),
			Raw:     string(checkoutOutput),
		}
	}

	// 检查是否有上游分支
	hasUpstream, err := r.HasUpstream(branch)
	if err != nil {
		return string(checkoutOutput), 0, &GitError{
			Type:    ErrorTypeUnknown,
			Message: "检查上游分支失败：" + err.Error(),
		}
	}
	if !hasUpstream {
		return "", 0, &GitError{
			Type:    ErrorTypeNoUpstream,
			Message: fmt.Sprintf("分支 '%s' 没有上游远程分支", branch),
		}
	}

	// Pull 操作（可重试）
	for attempts <= config.MaxRetries {
		pullCmd := exec.Command("git", "pull", "--ff-only")
		pullCmd.Dir = r.Path
		pullOutput, err := pullCmd.CombinedOutput()

		if err == nil {
			// 成功
			return string(pullOutput), attempts, nil
		}

		// 分类错误
		errType := classifyError(string(pullOutput), err)
		lastErr = &GitError{
			Type:    errType,
			Message: fmt.Sprintf("pull 失败：%v", err),
			Raw:     string(pullOutput),
		}

		// 判断是否可以重试
		if !lastErr.isRetryable() || !config.EnableRetry {
			return string(pullOutput), attempts, lastErr
		}

		// 网络错误，等待后重试
		if attempts < config.MaxRetries {
			time.Sleep(config.RetryDelay)
		}
		attempts++
	}

	// 达到最大重试次数
	return "", attempts, lastErr
}

// PullBranch 切换到指定分支并执行 git pull（兼容旧接口）
func (r *Repo) PullBranch(branch string) (string, error) {
	output, _, gitErr := r.PullBranchWithRetry(branch, &RetryConfig{
		MaxRetries:  1,
		EnableRetry: false,
	})
	if gitErr != nil {
		return output + "\nError: " + gitErr.Message, gitErr
	}
	return output, nil
}

// GetRemoteURL 获取远程仓库地址
func (r *Repo) GetRemoteURL() string {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = r.Path
	output, err := cmd.Output()
	if err != nil {
		return "-"
	}
	url := strings.TrimSpace(string(output))
	// 缩短过长的 URL
	if len(url) > 50 {
		return url[:47] + "..."
	}
	return url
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
