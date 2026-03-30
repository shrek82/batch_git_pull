package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// RepoInfo 存储仓库信息
type RepoInfo struct {
	Name       string // 项目名称（二级目录名）
	Path       string // 完整路径
	IsGitRepo  bool   // 是否为 git 仓库
}

// ScanChildDirs 扫描指定目录下的所有直接子目录
// 检查每个子目录本身是否是 Git 仓库（不递归进入更深层）
// 自动过滤隐藏目录（以.开头的目录）
func ScanChildDirs(baseDir string) ([]RepoInfo, error) {
	var repos []RepoInfo

	// 获取绝对路径
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}

	// 读取直接子目录
	entries, err := os.ReadDir(absBase)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		// 跳过隐藏目录（以.开头）
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		if !entry.IsDir() {
			continue
		}

		dirPath := filepath.Join(absBase, entry.Name())

		// 检查是否为 git 仓库
		gitPath := filepath.Join(dirPath, ".git")
		_, err := os.Stat(gitPath)
		isGitRepo := err == nil

		repos = append(repos, RepoInfo{
			Name:      entry.Name(),
			Path:      dirPath,
			IsGitRepo: isGitRepo,
		})
	}

	return repos, nil
}
