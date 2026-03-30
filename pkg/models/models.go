package models

// LastCommit 表示最后一次提交信息
type LastCommit struct {
	Hash    string
	Time    string
	Author  string
	Subject string
}

// UpdateResult 存储单个分支的更新结果
type UpdateResult struct {
	RepoName   string
	Branch     string
	Success    bool
	Output     string
	Error      string
	LastCommit *LastCommit // 最后一次提交信息
}

// RepoReport 存储单个仓库的报告
type RepoReport struct {
	RepoName      string
	RepoPath      string
	HasUncommitted bool
	BranchResults []UpdateResult
}

// Summary 存储最终简报
type Summary struct {
	TotalRepos       int
	ProcessedRepos   int
	SkippedRepos     int // 有未提交修改的仓库
	TotalBranches    int
	SuccessBranches  int
	FailedBranches   int
	RepoReports      []RepoReport
}

// UpdateTask 表示一个待处理的更新任务
type UpdateTask struct {
	RepoName string
	RepoPath string
	Branch   string
}
