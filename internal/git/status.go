package git

// GitStatus 表示 Git 仓库状态
type GitStatus struct {
	HasUncommitted bool
	CurrentBranch  string
	LocalBranches  []string
}

// CheckStatus 检查仓库状态
func CheckStatus(path string) (*GitStatus, error) {
	repo := &Repo{Path: path}

	hasUncommitted, err := repo.HasUncommittedChanges()
	if err != nil {
		return nil, err
	}

	currentBranch, err := repo.GetCurrentBranch()
	if err != nil {
		return nil, err
	}

	branches, err := repo.GetLocalBranches()
	if err != nil {
		return nil, err
	}

	return &GitStatus{
		HasUncommitted: hasUncommitted,
		CurrentBranch:  currentBranch,
		LocalBranches:  branches,
	}, nil
}
