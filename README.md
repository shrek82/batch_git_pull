# Batch Git Pull

一个用于批量更新指定目录下 Git 仓库的终端命令行工具。

## 功能特性

- **扫描子目录**：依次进入指定目录下的所有直接子目录
- **Git 仓库检测**：自动识别包含 `.git` 目录的仓库
- **未提交检查**：检测是否有未提交的修改，有则跳过并提示
- **多分支更新**：依次切换每个本地分支并执行 `git pull --ff-only`
- **错误重试**：网络错误时自动重试（最多 3 次，可配置）
- **彩色输出**：使用不同颜色区分成功、警告、错误信息
- **进度条**：实时显示更新进度
- **简报输出**：清晰展示每个项目、每个分支的更新结果

## 安装

```bash
go build -o batch_git_pull .
```

## 使用方法

```bash
# 更新当前目录下的子项目
./batch_git_pull

# 更新指定目录下的子项目
./batch_git_pull -d ./projects

# 查看帮助
./batch_git_pull --help
```

## 参数说明

| 参数 | 简写 | 说明 | 默认值 |
|------|------|------|--------|
| --dir | -d | 要扫描的目录路径 | . |
| --retries | -r | 最大重试次数（仅网络错误） | 3 |
| --delay | -i | 重试间隔（秒） | 2 |
| --no-retry | -n | 禁用重试 | false |

## 输出示例

```
ℹ 扫描目录：./projects
✓ 找到 3 个 Git 仓库

██████████████████████████████ 3/3

═ 批量更新简报 ═

📊 统计概览
  总仓库数：3
  已处理：2
  已跳过：1 (有未提交修改)
  分支总数：2
  成功分支：2

────────────────────────────────────────
📁 仓库详情

project-a (/path/to/projects/group1/project-a)
  main ✓ 已更新 (有新提交)
  dev ✓ 已更新 (已是最新)

project-b (/path/to/projects/group1/project-b)
  main ✓ 已更新

project-c (/path/to/projects/group2/project-c)
  ⚠ 有未提交的修改，已跳过
```

## 目录结构

```
batch_git_pull/
├── main.go                 # 程序入口
├── cmd/
│   └── root.go            # Cobra 根命令
├── internal/
│   ├── scanner/           # 目录扫描器
│   ├── git/               # Git 操作
│   ├── updater/           # 更新逻辑
│   └── ui/                # UI 样式和输出
└── pkg/
    └── models/            # 数据结构
```

## 技术栈

- **Golang** 1.25+
- **Cobra** - CLI 框架
- **Bubbletea** - TUI 框架
- **Lipgloss** - 样式定义
